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
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrFlowPermissionDenied = errors.New("没有该流程对象的操作权限")
	ErrFlowWorkConflict     = errors.New("流程实例已被其他操作更新，请刷新后重试")
	ErrFlowDuplicateBiz     = errors.New("同一业务对象已有在途流程实例")
	ErrFlowUrgeTooFrequent  = errors.New("催办间隔尚未结束")
)

type WorkService struct{}

type UrgeResult = model.UrgeResult

func (s *WorkService) Withdraw(ctx context.Context, req model.WorkAction) (model.TransitionExample, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return model.TransitionExample{}, errors.New("撤回流程需要登录用户身份")
	}
	var work model.TransitionExample
	err := global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var exists bool
		var err error
		work, exists, err = findWorkForParticipant(tx, req.WorkUUID)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("流程实例不存在")
		}
		if work.Starter != identity.UserID {
			return ErrFlowPermissionDenied
		}
		if work.Status == model.WorkStatusWithdrawn {
			return nil
		}
		if work.Status != model.WorkStatusRunning {
			return fmt.Errorf("实例状态[%s]不允许撤回", work.Status)
		}
		var processed int64
		if err = tx.Model(new(model.FlowTask)).
			Where("work_uuid = ? AND task_type = ?", work.WorkUUID, model.TaskTypeApprove).
			Where("status IN ? OR claimed_at IS NOT NULL OR source IN ?",
				[]string{model.TaskStatusDone, model.TaskStatusTransferred, model.TaskStatusExpired},
				[]string{model.TaskSourceAddSignBefore, model.TaskSourceAddSignAfter, model.TaskSourceTransfer, model.TaskSourceDelegate}).
			Count(&processed).Error; err != nil {
			return err
		}
		if processed > 0 {
			return errors.New("流程已有办理动作，不能撤回")
		}
		return terminateRunningWork(tx, &work, identity.UserID, model.WorkStatusWithdrawn, model.StepActionWithdraw, req.Comment)
	})
	if err == nil {
		triggerWorkNotifications(ctx, work.WorkUUID)
	}
	return work, err
}

func (s *WorkService) Cancel(ctx context.Context, req model.WorkAction) (model.TransitionExample, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return model.TransitionExample{}, errors.New("终止流程需要登录用户身份")
	}
	visible, exists, err := findWorkForManagement(global.KMA_DB.WithContext(ctx), req.WorkUUID)
	if err != nil {
		return model.TransitionExample{}, err
	}
	if !exists {
		return model.TransitionExample{}, ErrFlowPermissionDenied
	}
	if err = requireFlowPermission(ctx, visible.FlowUUID, PermissionManage); err != nil {
		return model.TransitionExample{}, err
	}
	var work model.TransitionExample
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var found bool
		work, found, err = findWorkForParticipant(tx, req.WorkUUID)
		if err != nil {
			return err
		}
		if !found {
			return errors.New("流程实例不存在")
		}
		if work.Status == model.WorkStatusCanceled {
			return nil
		}
		if work.Status != model.WorkStatusRunning {
			return fmt.Errorf("实例状态[%s]不允许终止", work.Status)
		}
		return terminateRunningWork(tx, &work, identity.UserID, model.WorkStatusCanceled, model.StepActionCancel, req.Comment)
	})
	if err == nil {
		triggerWorkNotifications(ctx, work.WorkUUID)
	}
	return work, err
}

func (s *WorkService) Urge(ctx context.Context, req model.WorkAction) (UrgeResult, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return UrgeResult{}, errors.New("催办需要登录用户身份")
	}
	work, exists, err := findWorkForParticipant(global.KMA_DB.WithContext(ctx), req.WorkUUID)
	if err != nil {
		return UrgeResult{}, err
	}
	if !exists {
		return UrgeResult{}, errors.New("流程实例不存在")
	}
	if work.Starter != identity.UserID {
		if _, visible, visibleErr := findWorkForManagement(global.KMA_DB.WithContext(ctx), req.WorkUUID); visibleErr != nil {
			return UrgeResult{}, visibleErr
		} else if !visible {
			return UrgeResult{}, ErrFlowPermissionDenied
		}
		if err = requireFlowPermission(ctx, work.FlowUUID, PermissionManage); err != nil {
			return UrgeResult{}, err
		}
	}
	result := UrgeResult{}
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		work, exists, err = findWorkForParticipant(tx, req.WorkUUID)
		if err != nil {
			return err
		}
		if !exists {
			return errors.New("流程实例不存在")
		}
		if work.Status != model.WorkStatusRunning {
			return fmt.Errorf("实例状态[%s]不允许催办", work.Status)
		}
		now := time.Now().UTC()
		minimumInterval := time.Duration(RuntimeFlowConfig().RemindIntervalMinutes) * time.Minute
		stepUpdate := tx.Model(new(model.TransitionExampleStep)).
			Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusActive).
			Where("last_remind_at IS NULL OR last_remind_at <= ?", now.Add(-minimumInterval)).
			Updates(map[string]any{
				"remind_count":        gorm.Expr("remind_count + 1"),
				"last_remind_at":      &now,
				"last_remind_by":      identity.UserID,
				"last_remind_comment": strings.TrimSpace(req.Comment),
			})
		if stepUpdate.Error != nil {
			return stepUpdate.Error
		}
		var activeStepCount int64
		if err = tx.Model(new(model.TransitionExampleStep)).
			Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusActive).
			Count(&activeStepCount).Error; err != nil {
			return err
		}
		if activeStepCount == 0 {
			return errors.New("实例当前没有可催办的活动步骤")
		}
		if stepUpdate.RowsAffected != activeStepCount {
			return fmt.Errorf("%w，不能小于 %d 分钟", ErrFlowUrgeTooFrequent, RuntimeFlowConfig().RemindIntervalMinutes)
		}
		var candidates []model.FlowTask
		if err = tx.Where("work_uuid = ? AND task_type = ? AND status = ?", work.WorkUUID, model.TaskTypeApprove, model.TaskStatusPending).
			Order("id asc").Find(&candidates).Error; err != nil {
			return err
		}
		activeTaskIDs := make([]uint, 0, len(candidates))
		for _, task := range candidates {
			if task.Source == model.TaskSourceAddSignAfter {
				ready, readyErr := isAfterAddSignReady(tx, task.SourceTaskID)
				if readyErr != nil {
					return readyErr
				}
				if !ready {
					continue
				}
			}
			activeTaskIDs = append(activeTaskIDs, task.ID)
		}
		if len(activeTaskIDs) == 0 {
			return errors.New("实例当前没有可催办的待办任务")
		}
		if err = tx.Model(new(model.FlowTask)).Where("id IN ? AND status = ?", activeTaskIDs, model.TaskStatusPending).
			Updates(map[string]any{"remind_count": gorm.Expr("remind_count + 1")}).Error; err != nil {
			return err
		}
		result = UrgeResult{Work: work, TaskCount: len(activeTaskIDs)}
		return nil
	})
	if err == nil {
		triggerWorkUrges(ctx, req.WorkUUID)
	}
	return result, err
}

func (s *WorkService) Start(ctx context.Context, req model.StartWork) (model.TransitionExample, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return model.TransitionExample{}, errors.New("发起流程需要登录用户身份")
	}
	req.OperationKey = strings.TrimSpace(req.OperationKey)
	if req.FlowUUID == uuid.Nil || req.OperationKey == "" {
		return model.TransitionExample{}, errors.New("flowUUID 和 operationKey 不能为空")
	}
	req.BizType = strings.TrimSpace(req.BizType)
	req.BizID = strings.TrimSpace(req.BizID)
	if (req.BizType == "") != (req.BizID == "") {
		return model.TransitionExample{}, errors.New("bizType 和 bizID 必须同时填写")
	}
	urgency, err := normalizeWorkUrgency(req.Urgency)
	if err != nil {
		return model.TransitionExample{}, err
	}
	if existing, exists, err := findWorkByStartOperation(global.KMA_DB.WithContext(ctx), identity.UserID, req.OperationKey); err != nil {
		return model.TransitionExample{}, err
	} else if exists {
		return existing, nil
	}

	allowed, err := (&GrantService{}).HasPermission(ctx, req.FlowUUID, PermissionStart)
	if err != nil {
		return model.TransitionExample{}, err
	}
	if !allowed {
		return model.TransitionExample{}, ErrFlowPermissionDenied
	}
	config := RuntimeFlowConfig()
	activeBizKey := buildActiveBusinessKey(req.FlowUUID, req.BizType, req.BizID, config.PreventDuplicateBiz)
	if activeBizKey != nil {
		if _, exists, lookupErr := findRunningWorkByBusiness(
			global.KMA_DB.WithContext(ctx), req.FlowUUID, req.BizType, req.BizID,
		); lookupErr != nil {
			return model.TransitionExample{}, lookupErr
		} else if exists {
			return model.TransitionExample{}, ErrFlowDuplicateBiz
		}
	}
	flow, exists, err := findFlowByUUID(global.KMA_DB.WithContext(ctx), req.FlowUUID)
	if err != nil {
		return model.TransitionExample{}, err
	}
	if !exists || !flow.Enabled || flow.CurrentVersionID == 0 {
		return model.TransitionExample{}, errors.New("流程未发布或已停用")
	}
	if req.VersionID > 0 && req.VersionID != flow.CurrentVersionID {
		return model.TransitionExample{}, errors.New("流程发布版本已变更，请刷新后重试")
	}
	version, exists, err := findFlowVersionByID(global.KMA_DB.WithContext(ctx), flow.CurrentVersionID)
	if err != nil {
		return model.TransitionExample{}, err
	}
	if !exists || version.Status != model.VersionStatusPublished {
		return model.TransitionExample{}, errors.New("流程当前发布版本不可用")
	}
	graph, err := graphFromSnapshot(version.GraphSnapshot)
	if err != nil {
		return model.TransitionExample{}, err
	}
	nodeOperators := normalizeStartNodeOperators(graph, parseNodeOperators(req.NodeOperators))
	if err = validateStartNodeOperators(graph, nodeOperators); err != nil {
		return model.TransitionExample{}, err
	}
	if operatorIDs := startNodeOperatorUserIDs(nodeOperators); len(operatorIDs) > 0 {
		if err = validateEnabledTaskUsers(global.KMA_DB.WithContext(datascope.WithSystem(ctx)), operatorIDs); err != nil {
			return model.TransitionExample{}, err
		}
	}
	runtimeGraph, err := (&FlowService{}).buildRuntimeGraph(graph)
	if err != nil {
		return model.TransitionExample{}, err
	}
	defaultTimeoutMinutes := defaultProcessTimeoutMinutes(graph)
	startNode, exists := runtimeGraph.Nodes[runtimeGraph.StartNodeID]
	if !exists {
		return model.TransitionExample{}, errors.New("流程缺少开始节点")
	}
	formNode, hasStartForm := startFormNode(runtimeGraph)
	if hasStartForm {
		if validateErr := validateNodeFormSubmission(ctx, formNode, req.Attr); validateErr != nil {
			return model.TransitionExample{}, fmt.Errorf("发起表单校验失败: %w", validateErr)
		}
	}
	pinnedVersionID := version.ID

	var work model.TransitionExample
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if existing, exists, lookupErr := findWorkByStartOperation(tx, identity.UserID, req.OperationKey); lookupErr != nil {
			return lookupErr
		} else if exists {
			work = existing
			return nil
		}
		currentFlow, exists, findErr := findFlowByUUID(tx, req.FlowUUID)
		if findErr != nil {
			return findErr
		}
		if !exists || !currentFlow.Enabled || currentFlow.CurrentVersionID == 0 {
			return errors.New("流程未发布或已停用")
		}
		if currentFlow.CurrentVersionID != pinnedVersionID {
			return errors.New("流程发布版本已变更，请刷新后重试")
		}
		currentVersion, exists, findErr := findFlowVersionByID(tx, pinnedVersionID)
		if findErr != nil {
			return findErr
		}
		if !exists || currentVersion.Status != model.VersionStatusPublished {
			return errors.New("流程当前发布版本不可用")
		}

		var activeCount int64
		if countErr := tx.Model(new(model.TransitionExample)).
			Where("starter = ? AND status = ?", identity.UserID, model.WorkStatusRunning).
			Count(&activeCount).Error; countErr != nil {
			return countErr
		}
		if activeCount >= int64(config.MaxActiveWorksPerUser) {
			return fmt.Errorf("在途流程已达到上限 %d", config.MaxActiveWorksPerUser)
		}

		serialNo, serialErr := nextFlowSerial(tx, config, time.Now())
		if serialErr != nil {
			return serialErr
		}
		workType := strings.TrimSpace(req.WorkType)
		if workType == "" {
			workType = "flow"
		}
		startedAt := time.Now().UTC()
		work = model.TransitionExample{
			Version:           1,
			FlowUUID:          req.FlowUUID,
			FlowVersionID:     pinnedVersionID,
			WorkUUID:          uuid.New(),
			WorkType:          workType,
			Title:             strings.TrimSpace(req.Title),
			SerialNo:          serialNo,
			BizType:           req.BizType,
			BizID:             req.BizID,
			BizActiveKey:      activeBizKey,
			Urgency:           urgency,
			DueAt:             dueAtFrom(startedAt, defaultTimeoutMinutes),
			Operator:          identity.UserID,
			Starter:           identity.UserID,
			StartOperationKey: req.OperationKey,
			Status:            model.WorkStatusRunning,
			Round:             1,
			NodeOperators:     mustJSON(nodeOperators),
			CurrentNodeIDs:    normalizeJSON(nil, "[]"),
			Attr:              normalizeJSON(req.Attr, "{}"),
		}
		if createErr := tx.Create(&work).Error; createErr != nil {
			if existing, found, lookupErr := findWorkByStartOperation(tx, identity.UserID, req.OperationKey); lookupErr == nil && found {
				work = existing
				return nil
			}
			return createErr
		}

		flowService := FlowService{}
		startStep := flowService.newStepByNode(work, startNode, 0)
		startStep.Status = model.StepStatusDone
		startStep.Action = model.StepActionStart
		startStep.Comment = "流程发起"
		startStep.Operator = identity.UserID
		startStep.Assignee = uintSliceJSON([]uint{identity.UserID})
		startStep.Attr = normalizeJSON(req.Attr, "{}")
		startStep.SnapshotAttr = normalizeJSON(req.Attr, "{}")
		if createErr := tx.Create(&startStep).Error; createErr != nil {
			return createErr
		}
		nodeOperators := parseNodeOperators(work.NodeOperators)
		if submitNode, autoSubmit := directInitiatorSubmissionNode(runtimeGraph); autoSubmit {
			submitStep := flowService.newStepByNode(work, submitNode, startStep.ID)
			submitStep.Status = model.StepStatusDone
			submitStep.Action = model.StepActionSubmit
			submitStep.Comment = "发起人提交"
			submitStep.Operator = identity.UserID
			submitStep.Assignee = uintSliceJSON([]uint{identity.UserID})
			submitStep.Attr = normalizeJSON(req.Attr, "{}")
			submitStep.SnapshotAttr = normalizeJSON(req.Attr, "{}")
			if createErr := tx.Create(&submitStep).Error; createErr != nil {
				return createErr
			}
			// 发起人提交等同于该节点审批通过：后继决策节点有 approve 分支时按该分支走，
			// 没有 approve 分支则保持空逻辑值，继续使用表达式或默认分支。
			submitLogic := flowService.approveRoutingLogic(runtimeGraph, submitNode.ID)
			if dispatchErr := flowService.dispatchFromNode(
				ctx, tx, runtimeGraph, &work, nodeOperators, submitNode.ID, submitLogic, submitStep.ID,
				identity.UserID, submitStep.Attr, 0,
			); dispatchErr != nil {
				return dispatchErr
			}
		} else {
			if dispatchErr := flowService.dispatchFromNode(
				ctx, tx, runtimeGraph, &work, nodeOperators, startNode.ID, "", startStep.ID,
				identity.UserID, startStep.Attr, 0,
			); dispatchErr != nil {
				return dispatchErr
			}
		}
		return flowService.refreshWorkState(tx, &work)
	})
	if err != nil && activeBizKey != nil {
		if _, exists, lookupErr := findRunningWorkByBusiness(
			global.KMA_DB.WithContext(ctx), req.FlowUUID, req.BizType, req.BizID,
		); lookupErr == nil && exists {
			return model.TransitionExample{}, ErrFlowDuplicateBiz
		}
	}
	if err == nil {
		triggerWorkNotifications(ctx, work.WorkUUID)
	}
	return work, err
}

func directInitiatorSubmissionNode(graph *runtimeGraph) (model.Node, bool) {
	node, exists := startFormNode(graph)
	if !exists {
		return model.Node{}, false
	}
	if strings.EqualFold(strings.TrimSpace(node.Data.AssigneeMode), "initiator") {
		return node, true
	}
	scope := parseAssigneeScope(node.Data.AssigneeScope)
	return node, scope != nil && scope.Type == "initiator"
}

func dueAtFrom(start time.Time, minutes int) *time.Time {
	if minutes <= 0 {
		return nil
	}
	dueAt := start.Add(time.Duration(minutes) * time.Minute)
	return &dueAt
}

func defaultProcessTimeoutMinutes(graph model.Graph) int {
	nodes := make(map[string]model.Node, len(graph.Nodes))
	outgoing := make(map[string][]string, len(graph.Nodes))
	startNodeID := ""
	for _, node := range graph.Nodes {
		nodes[node.ID] = node
		if node.Shape == model.START_NODE {
			startNodeID = node.ID
		}
	}
	for _, edge := range graph.Edges {
		outgoing[edge.Source.Cell] = append(outgoing[edge.Source.Cell], edge.Target.Cell)
	}
	if startNodeID == "" {
		return 0
	}

	const (
		visiting = 1
		visited  = 2
	)
	state := make(map[string]int, len(nodes))
	memo := make(map[string]int, len(nodes))
	var longestFrom func(string) int
	longestFrom = func(nodeID string) int {
		switch state[nodeID] {
		case visiting:
			return 0
		case visited:
			return memo[nodeID]
		}
		state[nodeID] = visiting
		longestChild := 0
		for _, targetID := range outgoing[nodeID] {
			if candidate := longestFrom(targetID); candidate > longestChild {
				longestChild = candidate
			}
		}
		minutes := 0
		if node, exists := nodes[nodeID]; exists && node.Shape == model.EVENT_NODE && node.Data.TimeoutMinutes > 0 {
			minutes = node.Data.TimeoutMinutes
		}
		memo[nodeID] = minutes + longestChild
		state[nodeID] = visited
		return memo[nodeID]
	}
	return longestFrom(startNodeID)
}

func normalizeWorkUrgency(value string) (string, error) {
	switch urgency := strings.TrimSpace(value); urgency {
	case "", "normal":
		return "normal", nil
	case "high", "urgent":
		return urgency, nil
	default:
		return "", errors.New("urgency 必须是 normal、high 或 urgent")
	}
}

func buildActiveBusinessKey(flowUUID uuid.UUID, bizType, bizID string, enabled bool) *string {
	if !enabled || flowUUID == uuid.Nil || bizType == "" || bizID == "" {
		return nil
	}
	sum := sha256.Sum256([]byte(flowUUID.String() + "|" + bizType + "|" + bizID))
	value := hex.EncodeToString(sum[:])
	return &value
}

func findRunningWorkByBusiness(
	db *gorm.DB,
	flowUUID uuid.UUID,
	bizType string,
	bizID string,
) (work model.TransitionExample, exists bool, err error) {
	query := db.Model(new(model.TransitionExample)).Where(
		"flow_uuid = ? AND biz_type = ? AND biz_id = ? AND status = ?",
		flowUUID, bizType, bizID, model.WorkStatusRunning,
	)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return work, false, err
	}
	result := query.Order("id asc").Limit(1).Find(&work)
	if result.Error != nil {
		return work, false, result.Error
	}
	return work, result.RowsAffected > 0, nil
}

func findWorkByStartOperation(db *gorm.DB, starter uint, operationKey string) (work model.TransitionExample, exists bool, err error) {
	query := db.Model(new(model.TransitionExample)).
		Where("starter = ? AND start_operation_key = ?", starter, operationKey)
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

func findWorkForManagement(db *gorm.DB, workUUID uuid.UUID) (work model.TransitionExample, exists bool, err error) {
	query := db.Model(new(model.TransitionExample)).Where("work_uuid = ?", workUUID)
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

func terminateRunningWork(
	tx *gorm.DB,
	work *model.TransitionExample,
	operator uint,
	workStatus string,
	stepAction string,
	comment string,
) error {
	now := time.Now().UTC()
	cancelState := gorm.Expr(
		"CASE WHEN notify_message_id > 0 THEN ? ELSE ? END",
		model.NotifyStateRecallPending, model.NotifyStateSkipped,
	)
	if err := tx.Model(new(model.FlowTask)).
		Where("work_uuid = ? AND status = ?", work.WorkUUID, model.TaskStatusPending).
		Updates(map[string]any{
			"status":       model.TaskStatusCanceled,
			"finished_at":  &now,
			"notify_state": cancelState,
		}).Error; err != nil {
		return err
	}
	if err := tx.Model(new(model.FlowTask)).
		Where("work_uuid = ? AND notify_message_id > 0 AND notify_state = ?", work.WorkUUID, model.NotifyStateSent).
		Update("notify_state", model.NotifyStateRecallPending).Error; err != nil {
		return err
	}
	if err := tx.Model(new(model.TransitionExampleStep)).
		Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusActive).
		Updates(map[string]any{
			"status":   model.StepStatusRolledBack,
			"action":   stepAction,
			"operator": operator,
			"comment":  strings.TrimSpace(comment),
		}).Error; err != nil {
		return err
	}
	work.Operator = operator
	work.Status = workStatus
	work.CurrentNodeIDs = normalizeJSON(nil, "[]")
	work.FinishedAt = &now
	return (&FlowService{}).refreshWorkState(tx, work)
}

func nextFlowSerial(tx *gorm.DB, config model.FlowConfig, now time.Time) (string, error) {
	layout := map[string]string{
		"yyyyMMdd": "20060102",
		"yyyyMM":   "200601",
		"yyyy":     "2006",
	}[config.SerialDateFormat]
	if layout == "" {
		return "", errors.New("实例编号日期格式无效")
	}
	prefix := strings.TrimSpace(config.SerialPrefix)
	datePart := now.Format(layout)
	sequence := model.FlowSerialSequence{Prefix: prefix, DatePart: datePart, Value: 1}
	if err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "prefix"}, {Name: "date_part"}},
		DoUpdates: clause.Assignments(map[string]any{
			"value":      gorm.Expr("value + 1"),
			"updated_at": now,
		}),
	}).Create(&sequence).Error; err != nil {
		return "", err
	}
	query := tx.Model(new(model.FlowSerialSequence)).Where("prefix = ? AND date_part = ?", prefix, datePart)
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return "", err
	}
	if count == 0 {
		return "", errors.New("实例编号序列创建失败")
	}
	if err := query.Limit(1).Find(&sequence).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%s%0*d", prefix, datePart, config.SerialDigits, sequence.Value), nil
}
