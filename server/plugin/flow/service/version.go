package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	pgorm "github.com/kumo-group/koauth/pkg/gorm"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type VersionService struct{}

func (s *VersionService) GetList(ctx context.Context, flowUUID uuid.UUID) ([]model.VersionListItem, error) {
	if err := requireFlowPermission(ctx, flowUUID, PermissionView); err != nil {
		return nil, err
	}
	db := global.KMA_DB.WithContext(ctx)
	var versions []model.FlowVersion
	if err := db.Where("flow_uuid = ?", flowUUID).Order("version_number asc, id asc").Find(&versions).Error; err != nil {
		return nil, err
	}
	type versionCount struct {
		FlowVersionID uint
		WorkCount     int64
	}
	var counts []versionCount
	if err := db.Model(new(model.TransitionExample)).
		Select("flow_version_id, COUNT(*) AS work_count").
		Where("flow_uuid = ? AND flow_version_id > 0", flowUUID).
		Group("flow_version_id").Find(&counts).Error; err != nil {
		return nil, err
	}
	countByVersion := make(map[uint]int64, len(counts))
	for _, count := range counts {
		countByVersion[count.FlowVersionID] = count.WorkCount
	}
	result := make([]model.VersionListItem, 0, len(versions))
	for _, version := range versions {
		result = append(result, model.VersionListItem{Version: version, WorkCount: countByVersion[version.ID]})
	}
	return result, nil
}

func (s *VersionService) Rollback(ctx context.Context, flowUUID uuid.UUID, versionID uint) (model.FlowVersion, error) {
	if err := requireFlowPermission(ctx, flowUUID, PermissionManage); err != nil {
		return model.FlowVersion{}, err
	}
	var draft model.FlowVersion
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		flow, exists, err := findFlowByUUID(tx, flowUUID)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("流程不存在")
		}
		target, exists, err := findFlowVersionByID(tx, versionID)
		if err != nil {
			return err
		}
		if !exists || target.FlowUUID != flowUUID || target.Status == model.VersionStatusDraft {
			return errors.New("回滚目标必须是该流程的历史发布版本")
		}
		if flow.DraftVersionID > 0 {
			currentDraft, found, lookupErr := findFlowVersionByID(tx, flow.DraftVersionID)
			if lookupErr != nil {
				return lookupErr
			}
			if found && currentDraft.Status == model.VersionStatusDraft {
				archive := tx.Model(new(model.FlowVersion)).
					Where("id = ? AND status = ?", currentDraft.ID, model.VersionStatusDraft).
					Update("status", model.VersionStatusDisabled)
				if archive.Error != nil {
					return archive.Error
				}
				if archive.RowsAffected != 1 {
					return errors.New("草稿已被并发修改")
				}
			}
		}
		var maxVersion uint
		if err = tx.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flowUUID).
			Select("COALESCE(MAX(version_number), 0)").Scan(&maxVersion).Error; err != nil {
			return err
		}
		draft = model.FlowVersion{
			FlowUUID: flowUUID, VersionNumber: maxVersion + 1, Status: model.VersionStatusDraft,
			GraphSnapshot: append(datatypes.JSON(nil), target.GraphSnapshot...), Checksum: target.Checksum,
		}
		if err = tx.Create(&draft).Error; err != nil {
			return err
		}
		return tx.Model(new(model.Flow)).Where("id = ?", flow.ID).Update("draft_version_id", draft.ID).Error
	})
	return draft, err
}

func (s *VersionService) SetStatus(ctx context.Context, flowUUID uuid.UUID, versionID uint, enabled bool) (model.FlowVersion, error) {
	if err := requireFlowPermission(ctx, flowUUID, PermissionManage); err != nil {
		return model.FlowVersion{}, err
	}
	var version model.FlowVersion
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		flow, exists, err := findFlowByUUID(tx, flowUUID)
		if err != nil {
			return err
		}
		if !exists || flow.CurrentVersionID != versionID {
			return errors.New("只能启停流程当前发布版本")
		}
		version, exists, err = findFlowVersionByID(tx, versionID)
		if err != nil {
			return err
		}
		if !exists || version.FlowUUID != flowUUID ||
			(version.Status != model.VersionStatusPublished && version.Status != model.VersionStatusDisabled) {
			return errors.New("当前版本状态不允许启停")
		}
		targetStatus := model.VersionStatusDisabled
		if enabled {
			targetStatus = model.VersionStatusPublished
		}
		if version.Status != targetStatus {
			update := tx.Model(new(model.FlowVersion)).
				Where("id = ? AND status = ?", version.ID, version.Status).
				Update("status", targetStatus)
			if update.Error != nil {
				return update.Error
			}
			if update.RowsAffected != 1 {
				return errors.New("版本状态已被并发修改")
			}
			version.Status = targetStatus
		}
		return tx.Model(new(model.Flow)).Where("id = ?", flow.ID).Update("enabled", enabled).Error
	})
	return version, err
}

func (s *VersionService) Publish(ctx context.Context, flowUUID uuid.UUID, publisher uint) (model.FlowVersion, error) {
	var published model.FlowVersion
	if err := requireFlowPermission(ctx, flowUUID, PermissionManage); err != nil {
		return published, err
	}
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		flow, exists, err := findFlowByUUID(tx, flowUUID)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("流程不存在")
		}
		draft, exists, err := findFlowVersionByID(tx, flow.DraftVersionID)
		if err != nil {
			return err
		}
		if !exists || draft.Status != model.VersionStatusDraft {
			return errors.New("流程没有可发布的草稿版本")
		}
		graph, err := graphFromSnapshot(draft.GraphSnapshot)
		if err != nil {
			return fmt.Errorf("草稿快照无效: %w", err)
		}
		flowService := FlowService{}
		if err = flowService.validateGraph(graph); err != nil {
			return fmt.Errorf("流程图校验失败: %w", err)
		}
		if err = flowService.validatePublishNodeConfigurationTx(ctx, tx, graph); err != nil {
			return fmt.Errorf("节点配置校验失败: %w", err)
		}
		if err = flowService.validateFormReferences(ctx, graph); err != nil {
			return err
		}

		now := time.Now().UTC()
		result := tx.Model(new(model.FlowVersion)).
			Where("id = ? AND status = ?", draft.ID, model.VersionStatusDraft).
			Updates(map[string]any{
				"status":       model.VersionStatusPublished,
				"published_at": &now,
				"published_by": publisher,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("草稿版本已被并发发布或修改")
		}
		draft.Status = model.VersionStatusPublished
		draft.PublishedAt = &now
		draft.PublishedBy = publisher
		published = draft

		nextDraft := model.FlowVersion{
			FlowUUID:      flowUUID,
			VersionNumber: draft.VersionNumber + 1,
			Status:        model.VersionStatusDraft,
			GraphSnapshot: append(datatypes.JSON(nil), draft.GraphSnapshot...),
			Checksum:      draft.Checksum,
		}
		if err = tx.Create(&nextDraft).Error; err != nil {
			return err
		}
		return tx.Model(new(model.Flow)).Where("id = ?", flow.ID).Updates(map[string]any{
			"current_version_id": published.ID,
			"draft_version_id":   nextDraft.ID,
			"enabled":            true,
		}).Error
	})
	return published, err
}

func (s *VersionService) saveDraftSnapshotTx(tx *gorm.DB, flowUUID uuid.UUID, graph model.Graph) error {
	snapshot, checksum, err := snapshotGraph(graph)
	if err != nil {
		return err
	}
	flow, exists, err := findFlowByUUID(tx, flowUUID)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("流程不存在")
	}
	if flow.DraftVersionID != 0 {
		draft, found, lookupErr := findFlowVersionByID(tx, flow.DraftVersionID)
		if lookupErr != nil {
			return lookupErr
		}
		if found && draft.Status == model.VersionStatusDraft {
			return tx.Model(new(model.FlowVersion)).Where("id = ? AND status = ?", draft.ID, model.VersionStatusDraft).
				Updates(map[string]any{"graph_snapshot": snapshot, "checksum": checksum}).Error
		}
	}

	var maxVersion uint
	if err = tx.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flowUUID).
		Select("COALESCE(MAX(version_number), 0)").Scan(&maxVersion).Error; err != nil {
		return err
	}
	draft := model.FlowVersion{
		FlowUUID:      flowUUID,
		VersionNumber: maxVersion + 1,
		Status:        model.VersionStatusDraft,
		GraphSnapshot: snapshot,
		Checksum:      checksum,
	}
	if err = tx.Create(&draft).Error; err != nil {
		return err
	}
	return tx.Model(new(model.Flow)).Where("id = ?", flow.ID).Update("draft_version_id", draft.ID).Error
}

func snapshotGraph(graph model.Graph) (datatypes.JSON, string, error) {
	clone := graph
	clone.KMA_MODEL = pgorm.KMA_MODEL{}
	for index := range clone.Nodes {
		clone.Nodes[index].PID = 0
		clone.Nodes[index].GraphID = 0
		clone.Nodes[index].Data.PID = 0
	}
	for index := range clone.Edges {
		clone.Edges[index].PID = 0
		clone.Edges[index].GraphID = 0
		clone.Edges[index].Data.PID = 0
		if clone.Edges[index].Source != nil {
			clone.Edges[index].Source.PID = 0
		}
		if clone.Edges[index].Target != nil {
			clone.Edges[index].Target.PID = 0
		}
	}
	raw, err := json.Marshal(clone)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(raw)
	return datatypes.JSON(raw), hex.EncodeToString(sum[:]), nil
}

func graphFromSnapshot(raw datatypes.JSON) (model.Graph, error) {
	var graph model.Graph
	if len(raw) == 0 || !json.Valid(raw) {
		return graph, errors.New("图快照为空或不是合法 JSON")
	}
	if err := json.Unmarshal(raw, &graph); err != nil {
		return graph, err
	}
	return graph, nil
}

func findFlowByUUID(db *gorm.DB, flowUUID uuid.UUID) (flow model.Flow, exists bool, err error) {
	query := db.Model(new(model.Flow)).Where("uuid = ?", flowUUID)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return flow, false, err
	}
	result := query.Limit(1).Find(&flow)
	if result.Error != nil {
		return flow, false, result.Error
	}
	return flow, result.RowsAffected > 0, nil
}

func findFlowVersionByID(db *gorm.DB, id uint) (version model.FlowVersion, exists bool, err error) {
	if id == 0 {
		return version, false, nil
	}
	query := db.Model(new(model.FlowVersion)).Where("id = ?", id)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return version, false, err
	}
	result := query.Limit(1).Find(&version)
	if result.Error != nil {
		return version, false, result.Error
	}
	return version, result.RowsAffected > 0, nil
}
