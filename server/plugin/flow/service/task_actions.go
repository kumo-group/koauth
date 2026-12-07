package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

func (s *TaskService) MarkRead(ctx context.Context, req model.TaskID) (model.FlowTask, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return model.FlowTask{}, errors.New("标记已阅需要登录用户身份")
	}
	var readTask model.FlowTask
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		task, exists, err := findTaskByID(tx, req.TaskID)
		if err != nil {
			return err
		}
		if !exists || task.TaskType != model.TaskTypeCC {
			return errors.New("抄送任务不存在")
		}
		if task.AssigneeID != identity.UserID {
			return ErrFlowPermissionDenied
		}
		if task.Status == model.TaskStatusDone && task.Action == model.TaskActionRead {
			readTask = task
			return nil
		}
		if task.Status != model.TaskStatusPending {
			return fmt.Errorf("抄送任务状态[%s]不允许标记已阅", task.Status)
		}
		now := time.Now().UTC()
		update := tx.Model(new(model.FlowTask)).
			Where("id = ? AND assignee_id = ? AND task_type = ? AND status = ?", task.ID, identity.UserID, model.TaskTypeCC, model.TaskStatusPending).
			Updates(map[string]any{
				"status":      model.TaskStatusDone,
				"action":      model.TaskActionRead,
				"finished_at": &now,
			})
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			reloaded, found, reloadErr := findTaskByID(tx, task.ID)
			if reloadErr == nil && found && reloaded.Status == model.TaskStatusDone && reloaded.Action == model.TaskActionRead {
				readTask = reloaded
				return nil
			}
			return errors.New("抄送任务已被并发更新")
		}
		task.Status = model.TaskStatusDone
		task.Action = model.TaskActionRead
		task.FinishedAt = &now
		readTask = task
		return nil
	})
	return readTask, err
}

func (s *TaskService) CommentCC(ctx context.Context, req model.CommentCC) (model.FlowTask, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return model.FlowTask{}, errors.New("抄送留言需要登录用户身份")
	}
	comment := strings.TrimSpace(req.Comment)
	if req.TaskID == 0 || comment == "" {
		return model.FlowTask{}, errors.New("taskID 和 comment 不能为空")
	}
	var commented model.FlowTask
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		task, exists, err := findTaskByID(tx, req.TaskID)
		if err != nil {
			return err
		}
		if !exists || task.TaskType != model.TaskTypeCC {
			return errors.New("抄送任务不存在")
		}
		if task.AssigneeID != identity.UserID {
			return ErrFlowPermissionDenied
		}
		if task.Status != model.TaskStatusPending && task.Status != model.TaskStatusDone {
			return fmt.Errorf("抄送任务状态[%s]不允许留言", task.Status)
		}
		step, found, err := findStepByID(tx, task.StepID)
		if err != nil {
			return err
		}
		if !found || !step.CCCanComment {
			return errors.New("当前节点未开启抄送留言")
		}
		if strings.TrimSpace(task.Comment) != "" {
			comment = strings.TrimSpace(task.Comment) + "\n" + comment
		}
		update := tx.Model(new(model.FlowTask)).
			Where("id = ? AND assignee_id = ? AND task_type = ? AND status IN ?", task.ID, identity.UserID, model.TaskTypeCC,
				[]string{model.TaskStatusPending, model.TaskStatusDone}).
			Update("comment", comment)
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return errors.New("抄送任务已被并发更新")
		}
		if err = tx.Create(&model.FlowTaskComment{
			WorkUUID: task.WorkUUID,
			TaskID:   task.ID,
			StepID:   task.StepID,
			UserID:   identity.UserID,
			Content:  strings.TrimSpace(req.Comment),
		}).Error; err != nil {
			return err
		}
		task.Comment = comment
		commented = task
		return nil
	})
	return commented, err
}

func (s *TaskService) Claim(ctx context.Context, req model.ClaimTask) (model.FlowTask, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return model.FlowTask{}, errors.New("抢占任务需要登录用户身份")
	}
	var claimed model.FlowTask
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		task, exists, err := findTaskByID(tx, req.TaskID)
		if err != nil {
			return err
		}
		if !exists || task.TaskType != model.TaskTypeApprove {
			return errors.New("审批任务不存在")
		}
		if task.AssigneeID != identity.UserID {
			return ErrFlowPermissionDenied
		}
		if task.Status != model.TaskStatusPending {
			return fmt.Errorf("任务状态[%s]不允许抢占", task.Status)
		}
		step, exists, err := findStepByID(tx, task.StepID)
		if err != nil {
			return err
		}
		if !exists || step.Status != model.StepStatusActive {
			return errors.New("任务所属步骤已不在活动状态")
		}
		if defaultString(step.SignMode, "any") != "any" {
			return errors.New("只有或签步骤允许抢占")
		}
		if task.ClaimedAt != nil {
			claimed = task
			return nil
		}

		now := time.Now().UTC()
		claim := tx.Model(new(model.FlowTask)).
			Where("id = ? AND assignee_id = ? AND status = ? AND claimed_at IS NULL", task.ID, identity.UserID, model.TaskStatusPending).
			Update("claimed_at", &now)
		if claim.Error != nil {
			return claim.Error
		}
		if claim.RowsAffected != 1 {
			return errors.New("任务已被并发抢占或处理")
		}
		cancelState := gorm.Expr(
			"CASE WHEN notify_message_id > 0 THEN ? ELSE ? END",
			model.NotifyStateRecallPending, model.NotifyStateSkipped,
		)
		if err = tx.Model(new(model.FlowTask)).
			Where(
				"step_id = ? AND id <> ? AND task_type = ? AND status = ?",
				task.StepID, task.ID, model.TaskTypeApprove, model.TaskStatusPending,
			).
			Updates(map[string]any{
				"status":       model.TaskStatusCanceled,
				"finished_at":  &now,
				"notify_state": cancelState,
			}).Error; err != nil {
			return err
		}
		task.ClaimedAt = &now
		claimed = task
		return nil
	})
	if err == nil {
		triggerWorkNotifications(ctx, claimed.WorkUUID)
	}
	return claimed, err
}

func (s *TaskService) Transfer(ctx context.Context, req model.TransferTask) (model.FlowTask, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return model.FlowTask{}, errors.New("转办任务需要登录用户身份")
	}
	req.OperationKey = strings.TrimSpace(req.OperationKey)
	if req.TaskID == 0 || req.AssigneeID == 0 || req.OperationKey == "" {
		return model.FlowTask{}, errors.New("taskID、assigneeID 和 operationKey 不能为空")
	}
	if req.AssigneeID == identity.UserID {
		return model.FlowTask{}, errors.New("不能把任务转办给自己")
	}

	var replacement model.FlowTask
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		source, exists, err := findTaskByID(tx, req.TaskID)
		if err != nil {
			return err
		}
		if !exists || source.TaskType != model.TaskTypeApprove {
			return errors.New("审批任务不存在")
		}
		if source.AssigneeID != identity.UserID {
			return ErrFlowPermissionDenied
		}
		taskKey := BuildTaskKey(TaskKeyInput{
			WorkUUID:     source.WorkUUID,
			StepID:       source.StepID,
			Round:        source.Round,
			TaskType:     model.TaskTypeApprove,
			AssigneeID:   req.AssigneeID,
			SourceTaskID: source.ID,
			OperationKey: req.OperationKey,
		})
		if existing, found, lookupErr := findTaskByKey(tx, taskKey); lookupErr != nil {
			return lookupErr
		} else if found {
			replacement = existing
			return nil
		}
		if source.Status != model.TaskStatusPending {
			return fmt.Errorf("任务状态[%s]不允许转办", source.Status)
		}
		step, found, err := findStepByID(tx, source.StepID)
		if err != nil {
			return err
		}
		if !found || step.Status != model.StepStatusActive {
			return errors.New("任务所属步骤已不在活动状态")
		}
		if !step.AllowTransfer {
			return errors.New("当前节点未开启转办")
		}
		if err = validateEnabledTaskUsers(tx, []uint{req.AssigneeID}); err != nil {
			return err
		}

		now := time.Now().UTC()
		notifyState := model.NotifyStateSkipped
		if source.NotifyMessageID > 0 {
			notifyState = model.NotifyStateRecallPending
		}
		update := tx.Model(new(model.FlowTask)).
			Where("id = ? AND assignee_id = ? AND status = ?", source.ID, identity.UserID, model.TaskStatusPending).
			Updates(map[string]any{
				"status":       model.TaskStatusTransferred,
				"action":       model.TaskActionTransfer,
				"comment":      strings.TrimSpace(req.Comment),
				"finished_at":  &now,
				"notify_state": notifyState,
			})
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return errors.New("任务已被并发处理")
		}
		created, err := s.CreateTasks(ctx, tx, TaskActivation{
			WorkUUID:     source.WorkUUID,
			StepID:       source.StepID,
			NodeID:       source.NodeID,
			Round:        source.Round,
			TaskType:     model.TaskTypeApprove,
			AssigneeIDs:  []uint{req.AssigneeID},
			Source:       model.TaskSourceTransfer,
			SourceTaskID: source.ID,
			OperationKey: req.OperationKey,
			DueAt:        source.DueAt,
		})
		if err != nil {
			return err
		}
		if len(created) != 1 {
			return errors.New("转办任务创建结果异常")
		}
		replacement = created[0]
		assignees := uniqueUint(append(parseUintSlice(step.Assignee), req.AssigneeID))
		return tx.Model(new(model.TransitionExampleStep)).
			Where("id = ? AND status = ?", step.ID, model.StepStatusActive).
			Update("assignee", uintSliceJSON(assignees)).Error
	})
	if err == nil {
		triggerWorkNotifications(ctx, replacement.WorkUUID)
	}
	return replacement, err
}

func (s *TaskService) AddSign(ctx context.Context, req model.AddSignTask) ([]model.FlowTask, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return nil, errors.New("加签任务需要登录用户身份")
	}
	req.OperationKey = strings.TrimSpace(req.OperationKey)
	position := strings.ToLower(strings.TrimSpace(req.Position))
	if req.TaskID == 0 || req.OperationKey == "" || len(req.AssigneeIDs) == 0 {
		return nil, errors.New("taskID、assigneeIDs 和 operationKey 不能为空")
	}
	var sourceType string
	switch position {
	case "before":
		sourceType = model.TaskSourceAddSignBefore
	case "after":
		sourceType = model.TaskSourceAddSignAfter
	default:
		return nil, errors.New("加签位置必须为 before 或 after")
	}
	assigneeIDs := uniqueNonZeroUint(req.AssigneeIDs)
	for _, assigneeID := range assigneeIDs {
		if assigneeID == identity.UserID {
			return nil, errors.New("不能给当前任务办理人本人加签")
		}
	}

	var added []model.FlowTask
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		source, exists, err := findTaskByID(tx, req.TaskID)
		if err != nil {
			return err
		}
		if !exists || source.TaskType != model.TaskTypeApprove {
			return errors.New("审批任务不存在")
		}
		if source.AssigneeID != identity.UserID {
			return ErrFlowPermissionDenied
		}
		if source.Source == model.TaskSourceAddSignBefore || source.Source == model.TaskSourceAddSignAfter {
			return errors.New("加签任务不能再次发起加签")
		}
		existing, err := findTasksBySourceOperation(tx, source.ID, sourceType, req.OperationKey)
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			if !sameTaskAssigneeSet(existing, assigneeIDs) {
				return errors.New("相同 operationKey 的加签办理人与首次请求不一致")
			}
			added = existing
			return nil
		}
		if source.Status != model.TaskStatusPending {
			return fmt.Errorf("任务状态[%s]不允许加签", source.Status)
		}
		step, found, err := findStepByID(tx, source.StepID)
		if err != nil {
			return err
		}
		if !found || step.Status != model.StepStatusActive {
			return errors.New("任务所属步骤已不在活动状态")
		}
		if !step.AllowAddSign {
			return errors.New("当前节点未开启加签")
		}
		if err = validateEnabledTaskUsers(tx, assigneeIDs); err != nil {
			return err
		}
		if defaultString(step.SignMode, "any") == "any" {
			if err = claimTaskForExclusiveAction(tx, &source); err != nil {
				return err
			}
		}
		added, err = s.CreateTasks(ctx, tx, TaskActivation{
			WorkUUID:     source.WorkUUID,
			StepID:       source.StepID,
			NodeID:       source.NodeID,
			Round:        source.Round,
			TaskType:     model.TaskTypeApprove,
			AssigneeIDs:  assigneeIDs,
			Source:       sourceType,
			SourceTaskID: source.ID,
			OperationKey: req.OperationKey,
			DueAt:        source.DueAt,
		})
		if err != nil {
			return err
		}
		comment := strings.TrimSpace(req.Comment)
		for index := range added {
			updates := map[string]any{"comment": comment}
			added[index].Comment = comment
			if sourceType == model.TaskSourceAddSignAfter {
				updates["notify_state"] = model.NotifyStateSkipped
				updates["notify_next_retry_at"] = nil
				added[index].NotifyState = model.NotifyStateSkipped
				added[index].NotifyNextRetryAt = nil
			}
			if err = tx.Model(new(model.FlowTask)).Where("id = ?", added[index].ID).Updates(updates).Error; err != nil {
				return err
			}
		}
		stepAssignees := uniqueUint(append(parseUintSlice(step.Assignee), assigneeIDs...))
		return tx.Model(new(model.TransitionExampleStep)).
			Where("id = ? AND status = ?", step.ID, model.StepStatusActive).
			Update("assignee", uintSliceJSON(stepAssignees)).Error
	})
	if err == nil && len(added) > 0 {
		triggerWorkNotifications(ctx, added[0].WorkUUID)
	}
	return added, err
}
