package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

type DelegationService struct{}

func (s *DelegationService) Create(ctx context.Context, input model.FlowDelegation) (model.FlowDelegation, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return model.FlowDelegation{}, errors.New("创建委托规则需要登录用户身份")
	}
	input.ID = 0
	input.OwnerUserID = identity.UserID
	input.StartAt = input.StartAt.UTC()
	input.EndAt = input.EndAt.UTC()
	if err := validateDelegationRule(ctx, global.KMA_DB.WithContext(ctx), input, 0); err != nil {
		return model.FlowDelegation{}, err
	}
	if err := global.KMA_DB.WithContext(ctx).Create(&input).Error; err != nil {
		return model.FlowDelegation{}, err
	}
	return input, nil
}

func (s *DelegationService) Update(ctx context.Context, input model.FlowDelegation) (model.FlowDelegation, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return model.FlowDelegation{}, errors.New("更新委托规则需要登录用户身份")
	}
	existing, found, err := findOwnedDelegation(global.KMA_DB.WithContext(ctx), input.ID, identity.UserID)
	if err != nil {
		return model.FlowDelegation{}, err
	}
	if !found {
		return model.FlowDelegation{}, ErrFlowPermissionDenied
	}
	input.OwnerUserID = identity.UserID
	input.StartAt = input.StartAt.UTC()
	input.EndAt = input.EndAt.UTC()
	if err = validateDelegationRule(ctx, global.KMA_DB.WithContext(ctx), input, input.ID); err != nil {
		return model.FlowDelegation{}, err
	}
	updates := map[string]any{
		"delegate_user_id": input.DelegateUserID,
		"flow_uuid":        input.FlowUUID,
		"start_at":         input.StartAt,
		"end_at":           input.EndAt,
		"enabled":          input.Enabled,
	}
	result := global.KMA_DB.WithContext(ctx).Model(new(model.FlowDelegation)).
		Where("id = ? AND owner_user_id = ?", input.ID, identity.UserID).
		Updates(updates)
	if result.Error != nil {
		return model.FlowDelegation{}, result.Error
	}
	if result.RowsAffected != 1 {
		return model.FlowDelegation{}, ErrFlowPermissionDenied
	}
	existing.DelegateUserID = input.DelegateUserID
	existing.FlowUUID = input.FlowUUID
	existing.StartAt = input.StartAt
	existing.EndAt = input.EndAt
	existing.Enabled = input.Enabled
	return existing, nil
}

func (s *DelegationService) Delete(ctx context.Context, id uint) error {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return errors.New("删除委托规则需要登录用户身份")
	}
	result := global.KMA_DB.WithContext(ctx).
		Where("id = ? AND owner_user_id = ?", id, identity.UserID).
		Delete(new(model.FlowDelegation))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrFlowPermissionDenied
	}
	return nil
}

func (s *DelegationService) ListMine(ctx context.Context) ([]model.FlowDelegation, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return nil, errors.New("查询委托规则需要登录用户身份")
	}
	var rules []model.FlowDelegation
	err := global.KMA_DB.WithContext(ctx).Where("owner_user_id = ?", identity.UserID).
		Order("start_at desc, id desc").Find(&rules).Error
	return rules, err
}

func (s *DelegationService) ListFlowOptions(ctx context.Context) ([]model.FlowOption, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return nil, errors.New("查询委托流程选项需要登录用户身份")
	}
	var options []model.FlowOption
	err := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).
		Table("kma_flow AS flow").
		Joins("JOIN kma_flow_version AS version ON version.id = flow.current_version_id AND version.deleted_at IS NULL").
		Where("flow.deleted_at IS NULL AND flow.enabled = ? AND version.status = ?", true, model.VersionStatusPublished).
		Select("flow.uuid, flow.name, flow.code, flow.category").
		Order("flow.category asc, flow.name asc, flow.id asc").Find(&options).Error
	return options, err
}

func validateDelegationRule(ctx context.Context, db *gorm.DB, rule model.FlowDelegation, excludeID uint) error {
	if rule.OwnerUserID == 0 || rule.DelegateUserID == 0 {
		return errors.New("委托人与受托人不能为空")
	}
	if rule.OwnerUserID == rule.DelegateUserID {
		return errors.New("不能委托给自己")
	}
	if !rule.StartAt.Before(rule.EndAt) {
		return errors.New("委托开始时间必须早于结束时间")
	}
	if err := validateEnabledTaskUsers(db, []uint{rule.DelegateUserID}); err != nil {
		return err
	}
	if rule.FlowUUID != nil {
		flow, exists, err := findFlowByUUID(db, *rule.FlowUUID)
		if err != nil {
			return err
		}
		if !exists || !flow.Enabled {
			return errors.New("委托范围流程不存在或已停用")
		}
	}
	if !rule.Enabled {
		return nil
	}

	systemDB := db.WithContext(datascope.WithSystem(ctx))
	overlap := systemDB.Model(new(model.FlowDelegation)).
		Where("owner_user_id = ? AND enabled = ? AND start_at < ? AND end_at > ?", rule.OwnerUserID, true, rule.EndAt, rule.StartAt)
	if excludeID > 0 {
		overlap = overlap.Where("id <> ?", excludeID)
	}
	overlap = delegationScopeOverlap(overlap, rule.FlowUUID)
	var count int64
	if err := overlap.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("同一流程范围内存在时间重叠的有效委托规则")
	}

	incoming := systemDB.Model(new(model.FlowDelegation)).
		Where("delegate_user_id = ? AND enabled = ? AND start_at < ? AND end_at > ?", rule.OwnerUserID, true, rule.EndAt, rule.StartAt)
	incoming = delegationScopeOverlap(incoming, rule.FlowUUID)
	if err := incoming.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("当前委托人已是同一时段的受托人，不能形成代理链")
	}

	outgoing := systemDB.Model(new(model.FlowDelegation)).
		Where("owner_user_id = ? AND enabled = ? AND start_at < ? AND end_at > ?", rule.DelegateUserID, true, rule.EndAt, rule.StartAt)
	outgoing = delegationScopeOverlap(outgoing, rule.FlowUUID)
	if err := outgoing.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("受托人在同一时段已有委托规则，不能形成代理链")
	}
	return nil
}

func delegationScopeOverlap(db *gorm.DB, flowUUID *uuid.UUID) *gorm.DB {
	if flowUUID == nil {
		return db
	}
	return db.Where("flow_uuid IS NULL OR flow_uuid = ?", *flowUUID)
}

func findOwnedDelegation(db *gorm.DB, id, ownerUserID uint) (rule model.FlowDelegation, exists bool, err error) {
	query := db.Model(new(model.FlowDelegation)).Where("id = ? AND owner_user_id = ?", id, ownerUserID)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return rule, false, err
	}
	result := query.Limit(1).Find(&rule)
	if result.Error != nil {
		return rule, false, result.Error
	}
	return rule, result.RowsAffected > 0, nil
}

func findActiveDelegation(ctx context.Context, tx *gorm.DB, ownerUserID uint, flowUUID uuid.UUID, at time.Time) (rule model.FlowDelegation, exists bool, err error) {
	query := tx.WithContext(datascope.WithSystem(ctx)).Model(new(model.FlowDelegation)).
		Where("owner_user_id = ? AND enabled = ? AND start_at <= ? AND end_at > ?", ownerUserID, true, at, at).
		Where("flow_uuid IS NULL OR flow_uuid = ?", flowUUID)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return rule, false, err
	}
	result := query.Order("CASE WHEN flow_uuid IS NULL THEN 1 ELSE 0 END, id asc").Limit(1).Find(&rule)
	if result.Error != nil {
		return rule, false, result.Error
	}
	return rule, result.RowsAffected > 0, nil
}

func (s *TaskService) applyActiveDelegations(
	ctx context.Context,
	tx *gorm.DB,
	work model.TransitionExample,
	tasks []model.FlowTask,
) ([]model.FlowTask, error) {
	result := make([]model.FlowTask, 0, len(tasks))
	now := time.Now().UTC()
	for _, task := range tasks {
		if task.TaskType != model.TaskTypeApprove || task.Source != model.TaskSourceNormal || task.Status != model.TaskStatusPending {
			result = append(result, task)
			continue
		}
		rule, exists, err := findActiveDelegation(ctx, tx, task.AssigneeID, work.FlowUUID, now)
		if err != nil {
			return nil, err
		}
		if !exists {
			result = append(result, task)
			continue
		}
		if err = validateEnabledTaskUsers(tx, []uint{rule.DelegateUserID}); err != nil {
			result = append(result, task)
			continue
		}
		notifyState := model.NotifyStateSkipped
		if task.NotifyMessageID > 0 {
			notifyState = model.NotifyStateRecallPending
		}
		update := tx.Model(new(model.FlowTask)).
			Where("id = ? AND status = ?", task.ID, model.TaskStatusPending).
			Updates(map[string]any{
				"status":       model.TaskStatusTransferred,
				"action":       model.TaskActionTransfer,
				"comment":      "系统委托",
				"finished_at":  &now,
				"notify_state": notifyState,
			})
		if update.Error != nil {
			return nil, update.Error
		}
		if update.RowsAffected != 1 {
			return nil, errors.New("委托原任务已被并发处理")
		}
		delegated, err := s.CreateTasks(ctx, tx, TaskActivation{
			WorkUUID:     task.WorkUUID,
			StepID:       task.StepID,
			NodeID:       task.NodeID,
			Round:        task.Round,
			TaskType:     model.TaskTypeApprove,
			AssigneeIDs:  []uint{rule.DelegateUserID},
			Source:       model.TaskSourceDelegate,
			SourceTaskID: task.ID,
			OperationKey: fmt.Sprintf("delegate:%d:%d", rule.ID, task.ID),
			DueAt:        task.DueAt,
		})
		if err != nil {
			return nil, err
		}
		result = append(result, delegated...)
	}
	return result, nil
}
