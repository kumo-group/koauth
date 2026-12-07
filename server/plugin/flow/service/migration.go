package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/kumo-group/koauth/core/global"
	system "github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
)

type MigrationService struct{}

type TaskBackfillResult struct {
	Scanned int `json:"scanned"`
	Created int `json:"created"`
	Skipped int `json:"skipped"`
}

type OwnershipBackfillResult struct {
	Scanned    int `json:"scanned"`
	Updated    int `json:"updated"`
	Unresolved int `json:"unresolved"`
}

func (s *MigrationService) BackfillLegacyTasks(ctx context.Context, batchSize int) (TaskBackfillResult, error) {
	result := TaskBackfillResult{}
	if err := requireSystemContext(ctx); err != nil {
		return result, err
	}
	if batchSize <= 0 || batchSize > 1000 {
		batchSize = 100
	}
	db := global.KMA_DB.WithContext(ctx)
	var total int64
	if err := db.Model(new(model.TransitionExampleStep)).Count(&total).Error; err != nil {
		return result, err
	}
	if total == 0 {
		return result, nil
	}

	var cursor uint
	for {
		var steps []model.TransitionExampleStep
		query := db.Where("id > ?", cursor).Order("id asc").Limit(batchSize)
		if err := query.Find(&steps).Error; err != nil {
			return result, err
		}
		if len(steps) == 0 {
			break
		}
		for _, step := range steps {
			cursor = step.ID
			result.Scanned++
			for _, assigneeID := range parseUintSlice(step.Assignee) {
				round := uint(step.Round)
				if round == 0 {
					round = 1
				}
				operationKey := fmt.Sprintf(
					"legacy:%s:%d:%d:%s:%d",
					step.WorkUUID, step.ID, round, model.TaskTypeApprove, assigneeID,
				)
				key := BuildTaskKey(TaskKeyInput{
					WorkUUID: step.WorkUUID, StepID: step.ID, Round: round,
					TaskType: model.TaskTypeApprove, AssigneeID: assigneeID, OperationKey: operationKey,
				})
				if _, exists, err := findTaskByKey(db, key); err != nil {
					return result, err
				} else if exists {
					result.Skipped++
					continue
				}
				taskStatus := model.TaskStatusDone
				notifyState := model.NotifyStateSkipped
				if step.Status == model.StepStatusActive {
					taskStatus = model.TaskStatusPending
					notifyState = model.NotifyStatePending
				}
				task := model.FlowTask{
					TaskKey: key, WorkUUID: step.WorkUUID, StepID: step.ID, NodeID: step.NodeID,
					Round: round, TaskType: model.TaskTypeApprove, AssigneeID: assigneeID,
					Status: taskStatus, Action: step.Action, Comment: step.Comment,
					Attr: normalizeJSON(step.Attr, "{}"), Source: model.TaskSourceNormal,
					OperationKey: operationKey, DueAt: step.DueAt, NotifyState: notifyState,
				}
				if err := db.Create(&task).Error; err != nil {
					if _, exists, lookupErr := findTaskByKey(db, key); lookupErr == nil && exists {
						result.Skipped++
						continue
					}
					return result, err
				}
				result.Created++
			}
		}
		if len(steps) < batchSize {
			break
		}
	}
	return result, nil
}

func (s *MigrationService) BackfillWorkOwnership(ctx context.Context, batchSize int) (OwnershipBackfillResult, error) {
	result := OwnershipBackfillResult{}
	if err := requireSystemContext(ctx); err != nil {
		return result, err
	}
	if batchSize <= 0 || batchSize > 1000 {
		batchSize = 100
	}
	db := global.KMA_DB.WithContext(ctx)
	var total int64
	if err := db.Model(new(model.TransitionExample)).Where("created_by = 0").Count(&total).Error; err != nil {
		return result, err
	}
	if total == 0 {
		return result, nil
	}

	var cursor uint
	for {
		var works []model.TransitionExample
		if err := db.Where("id > ? AND created_by = 0", cursor).Order("id asc").Limit(batchSize).Find(&works).Error; err != nil {
			return result, err
		}
		if len(works) == 0 {
			break
		}
		for _, work := range works {
			cursor = work.ID
			result.Scanned++
			userQuery := db.Model(new(system.SysUser)).Where("id = ?", work.Starter)
			var userCount int64
			if err := userQuery.Count(&userCount).Error; err != nil {
				return result, err
			}
			if userCount == 0 {
				result.Unresolved++
				continue
			}
			var user system.SysUser
			if err := userQuery.Limit(1).Find(&user).Error; err != nil {
				return result, err
			}
			update := db.Model(new(model.TransitionExample)).Where("id = ? AND created_by = 0", work.ID).
				Updates(map[string]any{"created_by": work.Starter, "dept_id": user.DeptId})
			if update.Error != nil {
				return result, update.Error
			}
			result.Updated += int(update.RowsAffected)
		}
		if len(works) < batchSize {
			break
		}
	}
	return result, nil
}

func requireSystemContext(ctx context.Context) error {
	identity, ok := datascope.FromContext(ctx)
	if !ok || !identity.IsSystem {
		return errors.New("迁移必须使用 system context")
	}
	return nil
}

func MigrateProductionData(ctx context.Context) (TaskBackfillResult, OwnershipBackfillResult, error) {
	systemCtx := datascope.WithSystem(ctx)
	tasks, err := (&MigrationService{}).BackfillLegacyTasks(systemCtx, 100)
	if err != nil {
		return tasks, OwnershipBackfillResult{}, err
	}
	ownership, err := (&MigrationService{}).BackfillWorkOwnership(systemCtx, 100)
	return tasks, ownership, err
}
