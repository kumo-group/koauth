package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

type TaskService struct{}

type TaskKeyInput struct {
	WorkUUID     uuid.UUID
	StepID       uint
	Round        uint
	TaskType     string
	AssigneeID   uint
	SourceTaskID uint
	OperationKey string
}

type TaskActivation struct {
	WorkUUID     uuid.UUID
	StepID       uint
	NodeID       string
	Round        uint
	TaskType     string
	AssigneeIDs  []uint
	Source       string
	SourceTaskID uint
	OperationKey string
	DueAt        *time.Time
}

type TaskCompleteResult = model.TaskCompleteResult

func (s *TaskService) Complete(ctx context.Context, req model.CompleteTask) (TaskCompleteResult, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return TaskCompleteResult{}, errors.New("办理任务需要登录用户身份")
	}
	return s.complete(ctx, req, identity.UserID, false)
}

func (s *TaskService) completeSystem(ctx context.Context, req model.CompleteTask) (TaskCompleteResult, error) {
	return s.complete(datascope.WithSystem(ctx), req, 0, true)
}

func (s *TaskService) complete(
	ctx context.Context,
	req model.CompleteTask,
	operatorID uint,
	systemAction bool,
) (TaskCompleteResult, error) {
	result := TaskCompleteResult{}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action != model.StepActionApprove && action != model.StepActionReject {
		return result, errors.New("任务动作必须为 approve 或 reject")
	}

	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		task, exists, err := findTaskByID(tx, req.TaskID)
		if err != nil {
			return err
		}
		if !exists || task.TaskType != model.TaskTypeApprove {
			return errors.New("审批任务不存在")
		}
		if !systemAction && task.AssigneeID != operatorID {
			return ErrFlowPermissionDenied
		}
		step, exists, err := findStepByID(tx, task.StepID)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("任务所属步骤不存在")
		}
		work, exists, err := findWorkForParticipant(tx, task.WorkUUID)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("任务所属实例不存在")
		}
		result.Task, result.Step, result.Work = task, step, work
		if task.Status != model.TaskStatusPending {
			if task.Status == model.TaskStatusDone {
				result.Duplicated = true
				return nil
			}
			return fmt.Errorf("任务状态[%s]不允许办理", task.Status)
		}
		if step.Status != model.StepStatusActive || work.Status != model.WorkStatusRunning {
			return errors.New("步骤或实例已不在可办理状态")
		}
		isBeforeAddSign := task.Source == model.TaskSourceAddSignBefore
		isAfterAddSign := task.Source == model.TaskSourceAddSignAfter
		isAddSign := isBeforeAddSign || isAfterAddSign
		if isAfterAddSign {
			ready, readyErr := isAfterAddSignReady(tx, task.SourceTaskID)
			if readyErr != nil {
				return readyErr
			}
			if !ready {
				return errors.New("原办理人尚未同意，后加签任务不能办理")
			}
		}
		if !isAddSign {
			pendingBefore, pendingErr := countPendingAddSignChildren(tx, task.ID, model.TaskSourceAddSignBefore)
			if pendingErr != nil {
				return pendingErr
			}
			if pendingBefore > 0 {
				return errors.New("前加签任务尚未全部完成")
			}
		}
		if action == model.StepActionApprove && !isAddSign && !systemAction {
			if err = (&FlowService{}).validateStepFormSubmission(ctx, step, req.Attr); err != nil {
				return fmt.Errorf("节点表单校验失败: %w", err)
			}
		}

		now := time.Now().UTC()
		finish := tx.Model(new(model.FlowTask)).
			Where("id = ? AND assignee_id = ? AND status = ?", task.ID, task.AssigneeID, model.TaskStatusPending).
			Updates(map[string]any{
				"status":              model.TaskStatusDone,
				"action":              action,
				"comment":             strings.TrimSpace(req.Comment),
				"attr":                normalizeJSON(req.Attr, "{}"),
				"finished_at":         &now,
				"timeout_attempt":     0,
				"timeout_lease_owner": "",
				"timeout_lease_until": nil,
				"timeout_last_error":  "",
			})
		if finish.Error != nil {
			return finish.Error
		}
		if finish.RowsAffected != 1 {
			reloaded, found, reloadErr := findTaskByID(tx, task.ID)
			if reloadErr == nil && found && reloaded.Status == model.TaskStatusDone {
				result.Task = reloaded
				result.Duplicated = true
				return nil
			}
			return errors.New("任务已被其他办理人处理")
		}
		task.Status = model.TaskStatusDone
		task.Action = action
		task.Comment = strings.TrimSpace(req.Comment)
		task.Attr = normalizeJSON(req.Attr, "{}")
		task.FinishedAt = &now
		task.TimeoutAttempt = 0
		task.TimeoutLeaseOwner = ""
		task.TimeoutLeaseUntil = nil
		task.TimeoutLastError = ""
		result.Task = task

		if !isAddSign || action == model.StepActionReject {
			counterColumn := "approved_count"
			if action == model.StepActionReject {
				counterColumn = "rejected_count"
			}
			counterUpdate := tx.Model(new(model.TransitionExampleStep)).
				Where("id = ? AND status = ?", step.ID, model.StepStatusActive).
				UpdateColumn(counterColumn, gorm.Expr(counterColumn+" + 1"))
			if counterUpdate.Error != nil {
				return counterUpdate.Error
			}
			if counterUpdate.RowsAffected != 1 {
				return errors.New("步骤已被其他办理人推进")
			}
		}
		step, _, err = findStepByID(tx, step.ID)
		if err != nil {
			return err
		}
		total, pending, aggregateErr := aggregateStepTasks(tx, step.ID)
		if aggregateErr != nil {
			return aggregateErr
		}
		decision := ""
		if isAddSign && action == model.StepActionReject {
			decision = model.StepActionReject
		} else if isBeforeAddSign {
			result.Step = step
			return nil
		} else {
			decision = decideStepOutcome(step, total, pending)
		}
		if !isAddSign && action == model.StepActionApprove {
			if err = activateAfterAddSignChildren(tx, task.ID); err != nil {
				return err
			}
		}
		if decision == model.StepActionApprove {
			blockingAfter, countErr := countBlockingAfterAddSignTasks(tx, step.ID)
			if countErr != nil {
				return countErr
			}
			if blockingAfter > 0 {
				decision = ""
			}
		}
		if decision == "" {
			result.Step = step
			return nil
		}

		cancelState := gorm.Expr(
			"CASE WHEN notify_message_id > 0 THEN ? ELSE ? END",
			model.NotifyStateRecallPending, model.NotifyStateSkipped,
		)
		if err = tx.Model(new(model.FlowTask)).
			Where(
				"step_id = ? AND task_type = ? AND status = ?",
				step.ID, model.TaskTypeApprove, model.TaskStatusPending,
			).
			Updates(map[string]any{
				"status":       model.TaskStatusCanceled,
				"finished_at":  &now,
				"notify_state": cancelState,
			}).Error; err != nil {
			return err
		}

		mergedAttr := mergeAttrWithPrevious(work.Attr, req.Attr)
		stepStatus := model.StepStatusDone
		if decision == model.StepActionReject {
			stepStatus = model.StepStatusRejected
		}
		stepUpdate := tx.Model(new(model.TransitionExampleStep)).
			Where("id = ? AND status = ?", step.ID, model.StepStatusActive).
			Updates(map[string]any{
				"status":        stepStatus,
				"action":        decision,
				"operator":      operatorID,
				"logic":         strings.TrimSpace(req.Logic),
				"comment":       strings.TrimSpace(req.Comment),
				"attr":          mergedAttr,
				"snapshot_attr": normalizeJSON(req.Attr, "{}"),
			})
		if stepUpdate.Error != nil {
			return stepUpdate.Error
		}
		if stepUpdate.RowsAffected != 1 {
			return errors.New("步骤已被其他办理人推进")
		}
		step.Status = stepStatus
		step.Action = decision
		step.Operator = operatorID
		step.Logic = strings.TrimSpace(req.Logic)
		step.Comment = strings.TrimSpace(req.Comment)
		step.Attr = mergedAttr
		step.SnapshotAttr = normalizeJSON(req.Attr, "{}")
		work.Operator = operatorID
		work.Attr = mergedAttr

		flowService := FlowService{}
		graph, graphErr := flowService.loadRuntimeGraphForWork(tx, work)
		if graphErr != nil {
			return graphErr
		}
		if decision == model.StepActionApprove {
			// 通过/驳回的走向都由下游决策节点决定：人工节点只负责聚合签批结论。
			// 决策节点没有 approve 分支时回退为空逻辑值，继续按表达式和默认分支解析。
			routingLogic := flowService.approveRoutingLogic(graph, step.NodeID)
			customLogic := strings.TrimSpace(step.Logic)
			if customLogic != "" && !strings.EqualFold(customLogic, model.StepActionReject) &&
				flowService.decisionLogicEdge(graph, step.NodeID, customLogic) {
				routingLogic = customLogic
			}
			if dispatchErr := flowService.dispatchFromNode(
				ctx, tx, graph, &work, parseNodeOperators(work.NodeOperators), step.NodeID,
				routingLogic, step.ID, operatorID, step.Attr, 0,
			); dispatchErr != nil {
				return dispatchErr
			}
		} else if decisionNode, routesThroughDecision := flowService.rejectDecisionNode(graph, step.NodeID); routesThroughDecision {
			if rejectErr := flowService.applyRejectDecisionBranch(
				ctx, tx, graph, &work, step, decisionNode, operatorID, strings.TrimSpace(req.Comment),
			); rejectErr != nil {
				return rejectErr
			}
		} else {
			if rejectErr := flowService.applyRejectPolicy(
				ctx, tx, graph, &work, step, operatorID, strings.TrimSpace(req.Comment),
			); rejectErr != nil {
				return rejectErr
			}
		}
		if err = flowService.refreshWorkState(tx, &work); err != nil {
			return err
		}
		result.Step = step
		result.Work = work
		result.Advanced = true
		return nil
	})
	if err == nil {
		triggerWorkNotifications(ctx, result.Work.WorkUUID)
		triggerWorkOutcome(ctx, result.Work)
	}
	return result, err
}

func BuildTaskKey(input TaskKeyInput) string {
	canonical := fmt.Sprintf(
		"%s|%d|%d|%s|%d|%d|%s",
		input.WorkUUID.String(),
		input.StepID,
		input.Round,
		strings.TrimSpace(input.TaskType),
		input.AssigneeID,
		input.SourceTaskID,
		strings.TrimSpace(input.OperationKey),
	)
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:])
}

func (s *TaskService) CreateTasks(ctx context.Context, db *gorm.DB, input TaskActivation) ([]model.FlowTask, error) {
	if db == nil {
		return nil, errors.New("flow task database is nil")
	}
	if input.WorkUUID == uuid.Nil || input.StepID == 0 || strings.TrimSpace(input.NodeID) == "" {
		return nil, errors.New("任务实例、步骤和节点不能为空")
	}
	if input.Round == 0 {
		input.Round = 1
	}
	if input.TaskType == "" {
		input.TaskType = model.TaskTypeApprove
	}
	if input.Source == "" {
		input.Source = model.TaskSourceNormal
	}
	input.OperationKey = strings.TrimSpace(input.OperationKey)
	if input.OperationKey == "" {
		if input.Source != model.TaskSourceNormal {
			return nil, errors.New("转办、加签和委托任务必须提供 operation_key")
		}
		input.OperationKey = fmt.Sprintf(
			"activate:%s:%d:%d:%s",
			input.WorkUUID.String(), input.StepID, input.Round, input.TaskType,
		)
	}

	assignees := uniqueNonZeroUint(input.AssigneeIDs)
	if len(assignees) == 0 {
		return nil, errors.New("任务办理人不能为空")
	}

	queryDB := db.WithContext(ctx)
	tasks := make([]model.FlowTask, 0, len(assignees))
	for _, assigneeID := range assignees {
		key := BuildTaskKey(TaskKeyInput{
			WorkUUID:     input.WorkUUID,
			StepID:       input.StepID,
			Round:        input.Round,
			TaskType:     input.TaskType,
			AssigneeID:   assigneeID,
			SourceTaskID: input.SourceTaskID,
			OperationKey: input.OperationKey,
		})
		existing, exists, err := findTaskByKey(queryDB, key)
		if err != nil {
			return nil, err
		}
		if exists {
			tasks = append(tasks, existing)
			continue
		}

		task := model.FlowTask{
			TaskKey:           key,
			WorkUUID:          input.WorkUUID,
			StepID:            input.StepID,
			NodeID:            input.NodeID,
			Round:             input.Round,
			TaskType:          input.TaskType,
			AssigneeID:        assigneeID,
			Status:            model.TaskStatusPending,
			Source:            input.Source,
			SourceTaskID:      input.SourceTaskID,
			OperationKey:      input.OperationKey,
			DueAt:             input.DueAt,
			NotifyState:       model.NotifyStatePending,
			NotifyNextRetryAt: timePointer(time.Now().UTC()),
		}
		if err = queryDB.Create(&task).Error; err != nil {
			// A concurrent creator may have won the unique task_key race.
			if existing, exists, lookupErr := findTaskByKey(queryDB, key); lookupErr == nil && exists {
				tasks = append(tasks, existing)
				continue
			}
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func findTaskByKey(db *gorm.DB, key string) (task model.FlowTask, exists bool, err error) {
	query := db.Model(new(model.FlowTask)).Where("task_key = ?", key)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return task, false, err
	}
	result := query.Limit(1).Find(&task)
	if result.Error != nil {
		return task, false, result.Error
	}
	return task, result.RowsAffected > 0, nil
}

func findTaskByID(db *gorm.DB, id uint) (task model.FlowTask, exists bool, err error) {
	query := db.Model(new(model.FlowTask)).Where("id = ?", id)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return task, false, err
	}
	result := query.Limit(1).Find(&task)
	if result.Error != nil {
		return task, false, result.Error
	}
	return task, result.RowsAffected > 0, nil
}

func findStepByID(db *gorm.DB, id uint) (step model.TransitionExampleStep, exists bool, err error) {
	query := db.Model(new(model.TransitionExampleStep)).Where("id = ?", id)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return step, false, err
	}
	result := query.Limit(1).Find(&step)
	if result.Error != nil {
		return step, false, result.Error
	}
	return step, result.RowsAffected > 0, nil
}

func findWorkForParticipant(db *gorm.DB, workUUID uuid.UUID) (work model.TransitionExample, exists bool, err error) {
	ctx := context.Background()
	if db.Statement != nil && db.Statement.Context != nil {
		ctx = db.Statement.Context
	}
	query := db.WithContext(datascope.WithSystem(ctx)).Model(new(model.TransitionExample)).
		Where("work_uuid = ?", workUUID)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return work, false, err
	}
	result := query.Limit(1).Find(&work)
	if result.Error != nil {
		return work, false, result.Error
	}
	return work, result.RowsAffected > 0, nil
}

func aggregateStepTasks(db *gorm.DB, stepID uint) (total int, pending int, err error) {
	eligibleStatuses := []string{model.TaskStatusPending, model.TaskStatusDone}
	addSignSources := []string{model.TaskSourceAddSignBefore, model.TaskSourceAddSignAfter}
	var totalCount int64
	if err = db.Model(new(model.FlowTask)).
		Where("step_id = ? AND task_type = ? AND status IN ? AND source NOT IN ?", stepID, model.TaskTypeApprove, eligibleStatuses, addSignSources).
		Count(&totalCount).Error; err != nil {
		return 0, 0, err
	}
	var pendingCount int64
	if err = db.Model(new(model.FlowTask)).
		Where("step_id = ? AND task_type = ? AND status = ? AND source NOT IN ?", stepID, model.TaskTypeApprove, model.TaskStatusPending, addSignSources).
		Count(&pendingCount).Error; err != nil {
		return 0, 0, err
	}
	return int(totalCount), int(pendingCount), nil
}

func claimTaskForExclusiveAction(tx *gorm.DB, source *model.FlowTask) error {
	if source.ClaimedAt != nil {
		return nil
	}
	now := time.Now().UTC()
	claim := tx.Model(new(model.FlowTask)).
		Where("id = ? AND status = ? AND claimed_at IS NULL", source.ID, model.TaskStatusPending).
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
	if err := tx.Model(new(model.FlowTask)).
		Where(
			"step_id = ? AND id <> ? AND task_type = ? AND status = ?",
			source.StepID, source.ID, model.TaskTypeApprove, model.TaskStatusPending,
		).
		Updates(map[string]any{
			"status":       model.TaskStatusCanceled,
			"finished_at":  &now,
			"notify_state": cancelState,
		}).Error; err != nil {
		return err
	}
	source.ClaimedAt = &now
	return nil
}

func findTasksBySourceOperation(db *gorm.DB, sourceTaskID uint, source, operationKey string) ([]model.FlowTask, error) {
	query := db.Model(new(model.FlowTask)).
		Where("source_task_id = ? AND source = ? AND operation_key = ?", sourceTaskID, source, operationKey)
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, nil
	}
	var tasks []model.FlowTask
	if err := query.Order("assignee_id asc").Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func sameTaskAssigneeSet(tasks []model.FlowTask, assigneeIDs []uint) bool {
	if len(tasks) != len(assigneeIDs) {
		return false
	}
	want := make(map[uint]struct{}, len(assigneeIDs))
	for _, id := range assigneeIDs {
		want[id] = struct{}{}
	}
	for _, task := range tasks {
		if _, exists := want[task.AssigneeID]; !exists {
			return false
		}
	}
	return true
}

func countPendingAddSignChildren(db *gorm.DB, sourceTaskID uint, source string) (int64, error) {
	var count int64
	err := db.Model(new(model.FlowTask)).
		Where("source_task_id = ? AND source = ? AND status = ?", sourceTaskID, source, model.TaskStatusPending).
		Count(&count).Error
	return count, err
}

func isAfterAddSignReady(db *gorm.DB, sourceTaskID uint) (bool, error) {
	parent, exists, err := findTaskByID(db, sourceTaskID)
	if err != nil || !exists {
		return false, err
	}
	return parent.Status == model.TaskStatusDone && parent.Action == model.StepActionApprove, nil
}

func activateAfterAddSignChildren(db *gorm.DB, sourceTaskID uint) error {
	now := time.Now().UTC()
	return db.Model(new(model.FlowTask)).
		Where("source_task_id = ? AND source = ? AND status = ?", sourceTaskID, model.TaskSourceAddSignAfter, model.TaskStatusPending).
		Updates(map[string]any{
			"notify_state":         model.NotifyStatePending,
			"notify_next_retry_at": &now,
		}).Error
}

func countBlockingAfterAddSignTasks(db *gorm.DB, stepID uint) (int64, error) {
	var count int64
	err := db.Table("kma_flow_task AS child").
		Joins("JOIN kma_flow_task AS parent ON parent.id = child.source_task_id").
		Where("child.step_id = ? AND child.source = ? AND child.status = ?", stepID, model.TaskSourceAddSignAfter, model.TaskStatusPending).
		Where("parent.status = ? AND parent.action = ?", model.TaskStatusDone, model.StepActionApprove).
		Where("child.deleted_at IS NULL AND parent.deleted_at IS NULL").
		Count(&count).Error
	return count, err
}

func decideStepOutcome(step model.TransitionExampleStep, total, pending int) string {
	if total <= 0 {
		return ""
	}
	signMode := defaultString(step.SignMode, "any")
	rejectMode := defaultString(step.RejectMode, "any")
	required := step.RequiredCount
	switch signMode {
	case "all":
		required = total
	case "ratio":
		if required <= 0 || required > total {
			return model.StepActionReject
		}
	default:
		required = 1
	}

	if step.ApprovedCount >= required {
		return model.StepActionApprove
	}
	if rejectMode == "any" && step.RejectedCount > 0 {
		return model.StepActionReject
	}
	if step.ApprovedCount+pending < required {
		return model.StepActionReject
	}
	return ""
}

func validateEnabledTaskUsers(db *gorm.DB, userIDs []uint) error {
	ids := uniqueNonZeroUint(userIDs)
	if len(ids) == 0 {
		return errors.New("任务办理人不能为空")
	}
	var count int64
	if err := db.Model(new(system.SysUser)).
		Where("id IN ? AND enable = ?", ids, 1).
		Count(&count).Error; err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return errors.New("任务办理人不存在或已停用")
	}
	return nil
}

func (flowService *FlowService) applyRejectPolicy(
	ctx context.Context,
	tx *gorm.DB,
	graph *runtimeGraph,
	work *model.TransitionExample,
	rejectedStep model.TransitionExampleStep,
	operator uint,
	reason string,
) error {
	policy := defaultString(rejectedStep.RejectPolicy, "terminate")
	if policy == "terminate" {
		work.Status = model.WorkStatusRejected
		return nil
	}

	var target model.TransitionExampleStep
	var exists bool
	var err error
	switch policy {
	case "to_prev":
		target, exists, err = findPreviousArtificialStep(tx, work.WorkUUID, rejectedStep.ID)
	case "to_start":
		target, exists, err = findFirstArtificialStep(tx, work.WorkUUID)
	case "to_node":
		target, exists, err = findArtificialStepByNode(tx, work.WorkUUID, rejectedStep.ID, rejectedStep.RejectTargetNodeID)
	default:
		return fmt.Errorf("不支持的驳回策略[%s]", policy)
	}
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("驳回策略[%s]没有可返回的历史人工节点", policy)
	}

	targetNode, exists := graph.Nodes[target.NodeID]
	if !exists || targetNode.Shape != model.EVENT_NODE {
		return errors.New("驳回目标人工节点不存在于实例锁定版本")
	}

	assignees := []uint{work.Starter}
	if policy != "to_start" {
		assignees, err = flowService.resolveNodeAssignees(
			ctx, *work, targetNode, parseNodeOperators(work.NodeOperators),
		)
		if err != nil {
			return err
		}
	}
	return flowService.rollbackToNode(
		ctx, tx, work, target, targetNode, rejectedStep, operator, reason, assignees, policy,
	)
}

// approveRoutingLogic 返回审批通过后传给下游决策节点的分支逻辑值。
//
// 决策节点配置了 approve 分支时传 approve；否则返回空值，让决策节点继续按
// 条件表达式或默认分支解析，保持历史图（例如内置流程的默认通过边）行为不变。
func (flowService *FlowService) approveRoutingLogic(graph *runtimeGraph, nodeID string) string {
	if flowService.decisionLogicEdge(graph, nodeID, model.StepActionApprove) {
		return model.StepActionApprove
	}
	return ""
}

// decisionLogicEdge 判断人工节点的后继决策节点是否存在指定逻辑值的分支。
func (flowService *FlowService) decisionLogicEdge(graph *runtimeGraph, nodeID, logic string) bool {
	decisionNode, exists := decisionSuccessor(graph, nodeID)
	if !exists {
		return false
	}
	for _, edge := range graph.Outgoing[decisionNode.ID] {
		if strings.EqualFold(strings.TrimSpace(edge.Logic), logic) {
			return true
		}
	}
	return false
}

// rejectDecisionNode 返回接管审批驳回走向的决策节点。
//
// 只有“人工节点唯一后继是决策节点、且该决策节点配置了 reject 分支”时才成立；
// 其余历史图继续使用节点自身的 rejectPolicy，避免改变已发布版本的运行语义。
func (flowService *FlowService) rejectDecisionNode(graph *runtimeGraph, nodeID string) (model.Node, bool) {
	decisionNode, exists := decisionSuccessor(graph, nodeID)
	if !exists {
		return model.Node{}, false
	}
	for _, edge := range graph.Outgoing[decisionNode.ID] {
		if strings.EqualFold(strings.TrimSpace(edge.Logic), model.StepActionReject) {
			return decisionNode, true
		}
	}
	return model.Node{}, false
}

// decisionSuccessor 返回人工节点唯一后继对应的决策节点。
func decisionSuccessor(graph *runtimeGraph, nodeID string) (model.Node, bool) {
	if graph == nil {
		return model.Node{}, false
	}
	edges := graph.Outgoing[nodeID]
	if len(edges) != 1 {
		return model.Node{}, false
	}
	next, exists := graph.Nodes[edges[0].TargetID]
	if !exists || next.Shape != model.DECISION_NODE {
		return model.Node{}, false
	}
	return next, true
}

// applyRejectDecisionBranch 沿下游决策节点的 reject 分支处理审批驳回。
//
// 驳回与通过共用同一套图路由：目标仍是已经办结的人工节点时按回退语义开启新一轮，
// 并恢复该节点的历史表单；目标是结束节点或自动节点时直接按图继续执行。
func (flowService *FlowService) applyRejectDecisionBranch(
	ctx context.Context,
	tx *gorm.DB,
	graph *runtimeGraph,
	work *model.TransitionExample,
	rejectedStep model.TransitionExampleStep,
	decisionNode model.Node,
	operator uint,
	reason string,
) error {
	rejectEdge, exists := findDecisionEdgeByLogic(graph.Outgoing[decisionNode.ID], model.StepActionReject)
	if !exists {
		return fmt.Errorf("决策节点[%s]未配置驳回分支", decisionNode.ID)
	}
	targetNode, exists := graph.Nodes[rejectEdge.TargetID]
	if !exists {
		return fmt.Errorf("驳回目标节点[%s]不存在", rejectEdge.TargetID)
	}
	if targetNode.Shape == model.EVENT_NODE {
		historical, executed, err := findArtificialStepByNode(
			tx, work.WorkUUID, rejectedStep.ID, targetNode.ID,
		)
		if err != nil {
			return err
		}
		if executed {
			assignees, err := flowService.resolveNodeAssignees(
				ctx, *work, targetNode, parseNodeOperators(work.NodeOperators),
			)
			if err != nil {
				return err
			}
			return flowService.rollbackToNode(
				ctx, tx, work, historical, targetNode, rejectedStep, operator, reason,
				assignees, model.StepActionReject,
			)
		}
	}
	return flowService.dispatchFromNode(
		ctx, tx, graph, work, parseNodeOperators(work.NodeOperators), rejectedStep.NodeID,
		model.StepActionReject, rejectedStep.ID, operator, rejectedStep.Attr, 0,
	)
}

// findDecisionEdgeByLogic 按分支逻辑值匹配决策节点出线，比较时忽略大小写与首尾空格。
func findDecisionEdgeByLogic(edges []runtimeEdge, logic string) (runtimeEdge, bool) {
	for _, edge := range edges {
		if strings.EqualFold(strings.TrimSpace(edge.Logic), logic) {
			return edge, true
		}
	}
	return runtimeEdge{}, false
}

// rollbackToNode 把驳回落到指定人工节点：取消当前轮未办结任务和活动步骤，
// 开启新一轮并恢复目标节点的历史表单数据。
func (flowService *FlowService) rollbackToNode(
	ctx context.Context,
	tx *gorm.DB,
	work *model.TransitionExample,
	target model.TransitionExampleStep,
	targetNode model.Node,
	rejectedStep model.TransitionExampleStep,
	operator uint,
	reason string,
	assignees []uint,
	operationKind string,
) error {
	now := time.Now().UTC()
	cancelState := gorm.Expr(
		"CASE WHEN notify_message_id > 0 THEN ? ELSE ? END",
		model.NotifyStateRecallPending, model.NotifyStateSkipped,
	)
	if err := tx.Model(new(model.FlowTask)).
		Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.TaskStatusPending).
		Updates(map[string]any{
			"status":       model.TaskStatusCanceled,
			"finished_at":  &now,
			"notify_state": cancelState,
		}).Error; err != nil {
		return err
	}
	if err := tx.Model(new(model.TransitionExampleStep)).
		Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusActive).
		Updates(map[string]any{
			"status":   model.StepStatusRolledBack,
			"action":   model.StepActionRollback,
			"operator": operator,
			"comment":  reason,
		}).Error; err != nil {
		return err
	}

	work.Round++
	work.Status = model.WorkStatusRunning
	work.Operator = operator
	work.FinishedAt = nil

	rollbackStep := flowService.newStepByNode(*work, targetNode, rejectedStep.ID)
	rollbackStep.Status = model.StepStatusActive
	rollbackStep.Action = model.StepActionRollback
	rollbackStep.Comment = reason
	rollbackStep.Assignee = uintSliceJSON(assignees)
	rollbackStep.Attr = historicalStepPayload(target)
	work.Attr = rollbackStep.Attr
	if err := tx.Create(&rollbackStep).Error; err != nil {
		return err
	}

	taskService := TaskService{}
	createdTasks, err := taskService.CreateTasks(ctx, tx, TaskActivation{
		WorkUUID:     work.WorkUUID,
		StepID:       rollbackStep.ID,
		NodeID:       rollbackStep.NodeID,
		Round:        uint(rollbackStep.Round),
		TaskType:     model.TaskTypeApprove,
		AssigneeIDs:  assignees,
		Source:       model.TaskSourceNormal,
		OperationKey: fmt.Sprintf("reject:%s:%d:%d:%s", work.WorkUUID, rejectedStep.ID, rollbackStep.Round, operationKind),
		DueAt:        rollbackStep.DueAt,
	})
	if err != nil {
		return err
	}
	_, err = taskService.applyActiveDelegations(ctx, tx, *work, createdTasks)
	return err
}

func findPreviousArtificialStep(db *gorm.DB, workUUID uuid.UUID, beforeID uint) (step model.TransitionExampleStep, exists bool, err error) {
	query := db.Model(new(model.TransitionExampleStep)).
		Where("work_uuid = ? AND id < ? AND node_shape = ? AND status IN ?", workUUID, beforeID, model.EVENT_NODE,
			[]string{model.StepStatusDone, model.StepStatusRejected, model.StepStatusRolledBack})
	return findOrderedStep(query, "id desc")
}

func findFirstArtificialStep(db *gorm.DB, workUUID uuid.UUID) (step model.TransitionExampleStep, exists bool, err error) {
	query := db.Model(new(model.TransitionExampleStep)).
		Where("work_uuid = ? AND node_shape = ?", workUUID, model.EVENT_NODE)
	return findOrderedStep(query, "id asc")
}

func findArtificialStepByNode(db *gorm.DB, workUUID uuid.UUID, beforeID uint, nodeID string) (step model.TransitionExampleStep, exists bool, err error) {
	nodeID = strings.TrimSpace(nodeID)
	if nodeID == "" {
		return step, false, errors.New("指定节点驳回缺少目标节点")
	}
	query := db.Model(new(model.TransitionExampleStep)).
		Where("work_uuid = ? AND id < ? AND node_id = ? AND node_shape = ? AND status IN ?", workUUID, beforeID, nodeID, model.EVENT_NODE,
			[]string{model.StepStatusDone, model.StepStatusRejected, model.StepStatusRolledBack})
	return findOrderedStep(query, "id desc")
}

func findOrderedStep(query *gorm.DB, order string) (step model.TransitionExampleStep, exists bool, err error) {
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return step, false, err
	}
	result := query.Order(order).Limit(1).Find(&step)
	if result.Error != nil {
		return step, false, result.Error
	}
	return step, result.RowsAffected > 0, nil
}

func historicalStepPayload(step model.TransitionExampleStep) []byte {
	if len(step.SnapshotAttr) > 0 && string(step.SnapshotAttr) != "null" {
		return normalizeJSON(step.SnapshotAttr, "{}")
	}
	return normalizeJSON(step.Attr, "{}")
}

func uniqueNonZeroUint(values []uint) []uint {
	result := make([]uint, 0, len(values))
	seen := make(map[uint]struct{}, len(values))
	for _, value := range values {
		if value == 0 {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func timePointer(value time.Time) *time.Time {
	return &value
}
