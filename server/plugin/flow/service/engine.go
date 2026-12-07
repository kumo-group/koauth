package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type runtimeEdge struct {
	ID         string
	SourceID   string
	TargetID   string
	Logic      string
	Expression string
}

type runtimeGraph struct {
	Nodes       map[string]model.Node
	Outgoing    map[string][]runtimeEdge
	Incoming    map[string][]runtimeEdge
	StartNodeID string
}

func (flowService *FlowService) loadRuntimeGraph(tx *gorm.DB, flowUUID uuid.UUID) (*runtimeGraph, error) {
	if flowUUID == uuid.Nil {
		return nil, errors.New("flowUUID不能为空")
	}
	var graph model.Graph
	query := tx.Model(new(model.Graph)).Where("flow_uuid = ?", flowUUID.String())
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, errors.New("流程图不存在，请先保存流程图")
	}
	err := tx.Preload("Nodes").
		Preload("Nodes.Data").
		Preload("Edges").
		Preload("Edges.Data").
		Preload("Edges.Source").
		Preload("Edges.Target").
		Limit(1).Find(&graph, "flow_uuid = ?", flowUUID.String()).Error
	if err != nil {
		return nil, err
	}
	return flowService.buildRuntimeGraph(graph)
}

func (flowService *FlowService) loadRuntimeGraphForWork(tx *gorm.DB, work model.TransitionExample) (*runtimeGraph, error) {
	if work.FlowVersionID == 0 {
		return flowService.loadRuntimeGraph(tx, work.FlowUUID)
	}
	version, exists, err := findFlowVersionByID(tx, work.FlowVersionID)
	if err != nil {
		return nil, err
	}
	if !exists || version.FlowUUID != work.FlowUUID {
		return nil, errors.New("实例锁定的流程版本不存在")
	}
	graph, err := graphFromSnapshot(version.GraphSnapshot)
	if err != nil {
		return nil, err
	}
	return flowService.buildRuntimeGraph(graph)
}

func (flowService *FlowService) buildRuntimeGraph(graph model.Graph) (*runtimeGraph, error) {
	if err := flowService.validateGraph(graph); err != nil {
		return nil, fmt.Errorf("流程图校验失败: %w", err)
	}

	rg := &runtimeGraph{
		Nodes:       map[string]model.Node{},
		Outgoing:    map[string][]runtimeEdge{},
		Incoming:    map[string][]runtimeEdge{},
		StartNodeID: "",
	}
	for _, node := range graph.Nodes {
		rg.Nodes[node.ID] = node
		if node.Shape == model.START_NODE {
			if rg.StartNodeID != "" {
				return nil, errors.New("流程图存在多个开始节点")
			}
			rg.StartNodeID = node.ID
		}
	}
	if rg.StartNodeID == "" {
		return nil, errors.New("流程图缺少开始节点")
	}

	for _, edge := range graph.Edges {
		re := runtimeEdge{
			ID:         edge.ID,
			SourceID:   edge.Source.Cell,
			TargetID:   edge.Target.Cell,
			Logic:      strings.TrimSpace(edge.Data.Logic),
			Expression: strings.TrimSpace(edge.Data.Expression),
		}
		rg.Outgoing[re.SourceID] = append(rg.Outgoing[re.SourceID], re)
		rg.Incoming[re.TargetID] = append(rg.Incoming[re.TargetID], re)
	}

	for nodeID := range rg.Outgoing {
		sort.Slice(rg.Outgoing[nodeID], func(i, j int) bool {
			return rg.Outgoing[nodeID][i].ID < rg.Outgoing[nodeID][j].ID
		})
	}
	for nodeID := range rg.Incoming {
		sort.Slice(rg.Incoming[nodeID], func(i, j int) bool {
			return rg.Incoming[nodeID][i].ID < rg.Incoming[nodeID][j].ID
		})
	}

	return rg, nil
}

func (flowService *FlowService) dispatchFromNode(ctx context.Context, tx *gorm.DB, graph *runtimeGraph, work *model.TransitionExample, nodeOperators map[string][]uint, fromNodeID, logic string, fromStepID uint, operator uint, attr datatypes.JSON, depth int) error {
	if depth > 64 {
		return errors.New("流程图自动节点深度超过限制，请检查是否存在循环")
	}
	fromNode, ok := graph.Nodes[fromNodeID]
	if !ok {
		return fmt.Errorf("节点[%s]不存在", fromNodeID)
	}
	edges, err := flowService.selectNextEdges(fromNode, graph.Outgoing[fromNodeID], logic, attr)
	if err != nil {
		return err
	}
	for _, edge := range edges {
		nextLogic := logic
		if fromNode.Shape == model.DECISION_NODE {
			nextLogic = strings.TrimSpace(edge.Logic)
		}
		if err = flowService.activateNode(ctx, tx, graph, work, nodeOperators, edge.TargetID, nextLogic, fromStepID, operator, attr, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (flowService *FlowService) activateNode(ctx context.Context, tx *gorm.DB, graph *runtimeGraph, work *model.TransitionExample, nodeOperators map[string][]uint, nodeID, logic string, fromStepID uint, operator uint, attr datatypes.JSON, depth int) error {
	if depth > 64 {
		return errors.New("流程图自动节点深度超过限制，请检查是否存在循环")
	}
	node, ok := graph.Nodes[nodeID]
	if !ok {
		return fmt.Errorf("节点[%s]不存在", nodeID)
	}

	switch node.Shape {
	case model.EVENT_NODE:
		assignee, err := flowService.resolveNodeAssignees(ctx, *work, node, nodeOperators)
		if err != nil {
			return err
		}
		step := flowService.newStepByNode(*work, node, fromStepID)
		step.Status = model.StepStatusActive
		step.Action = model.StepActionSystem
		step.Assignee = uintSliceJSON(assignee)
		step.Attr = normalizeJSON(attr, "{}")
		work.Attr = normalizeJSON(attr, "{}")
		if err = tx.Create(&step).Error; err != nil {
			return err
		}
		taskService := TaskService{}
		approvalTasks, err := taskService.CreateTasks(ctx, tx, TaskActivation{
			WorkUUID:     work.WorkUUID,
			StepID:       step.ID,
			NodeID:       step.NodeID,
			Round:        uint(step.Round),
			TaskType:     model.TaskTypeApprove,
			AssigneeIDs:  assignee,
			Source:       model.TaskSourceNormal,
			OperationKey: fmt.Sprintf("activate:%s:%d:%d", work.WorkUUID, step.ID, step.Round),
			DueAt:        step.DueAt,
		})
		if err != nil {
			return err
		}
		if _, err = taskService.applyActiveDelegations(ctx, tx, *work, approvalTasks); err != nil {
			return err
		}
		ccScope := parseAssigneeScope(node.Data.CCScope)
		if ccScope == nil {
			return nil
		}
		ccAssignees, err := flowService.expandAssigneeScope(ctx, *ccScope, work.Starter)
		if err != nil {
			return fmt.Errorf("解析节点[%s]抄送人失败: %w", node.ID, err)
		}
		// 空用户来源 {type:"user",ids:[]} 表示未配置抄送，不应生成空任务导致流程中断。
		if len(ccAssignees) == 0 {
			return nil
		}
		_, err = taskService.CreateTasks(ctx, tx, TaskActivation{
			WorkUUID:     work.WorkUUID,
			StepID:       step.ID,
			NodeID:       step.NodeID,
			Round:        uint(step.Round),
			TaskType:     model.TaskTypeCC,
			AssigneeIDs:  ccAssignees,
			Source:       model.TaskSourceNormal,
			OperationKey: fmt.Sprintf("cc:activate:%s:%d:%d", work.WorkUUID, step.ID, step.Round),
		})
		return err
	case model.HTTP_NODE:
		nextAttr, stepAttr, execErr := flowService.executeHTTPNode(node, attr)
		if execErr != nil {
			return execErr
		}
		step := flowService.newStepByNode(*work, node, fromStepID)
		step.Status = model.StepStatusDone
		step.Action = model.StepActionSystem
		step.Operator = operator
		step.Logic = logic
		step.Attr = normalizeJSON(stepAttr, "{}")
		step.Assignee = uintSliceJSON(nil)
		if err := tx.Create(&step).Error; err != nil {
			return err
		}
		work.Attr = normalizeJSON(nextAttr, "{}")
		return flowService.dispatchFromNode(ctx, tx, graph, work, nodeOperators, node.ID, logic, step.ID, operator, nextAttr, depth+1)
	case model.SCRIPT_NODE:
		nextAttr, stepAttr, execErr := flowService.executeScriptNode(node, attr)
		if execErr != nil {
			return execErr
		}
		step := flowService.newStepByNode(*work, node, fromStepID)
		step.Status = model.StepStatusDone
		step.Action = model.StepActionSystem
		step.Operator = operator
		step.Logic = logic
		step.Attr = normalizeJSON(stepAttr, "{}")
		step.Assignee = uintSliceJSON(nil)
		if err := tx.Create(&step).Error; err != nil {
			return err
		}
		work.Attr = normalizeJSON(nextAttr, "{}")
		return flowService.dispatchFromNode(ctx, tx, graph, work, nodeOperators, node.ID, logic, step.ID, operator, nextAttr, depth+1)
	case model.MERGE_NODE:
		ready, mergedLogic, mergeStep, err := flowService.tryCompleteMergeNode(ctx, tx, graph, work, node, fromStepID, operator, attr)
		if err != nil {
			return err
		}
		if !ready {
			return nil
		}
		work.Attr = normalizeJSON(attr, "{}")
		return flowService.dispatchFromNode(ctx, tx, graph, work, nodeOperators, node.ID, mergedLogic, mergeStep.ID, operator, attr, depth+1)
	case model.END_NODE, model.END_SUCCESS_NODE, model.END_FAIL_NODE:
		step := flowService.newStepByNode(*work, node, fromStepID)
		step.Status = model.StepStatusDone
		step.Action = model.StepActionSystem
		step.Operator = operator
		step.Logic = logic
		step.Attr = normalizeJSON(attr, "{}")
		step.Assignee = uintSliceJSON(nil)
		work.Attr = normalizeJSON(attr, "{}")
		return tx.Create(&step).Error
	default:
		step := flowService.newStepByNode(*work, node, fromStepID)
		step.Status = model.StepStatusDone
		step.Action = model.StepActionSystem
		step.Operator = operator
		step.Logic = logic
		step.Attr = normalizeJSON(attr, "{}")
		step.Assignee = uintSliceJSON(nil)
		if err := tx.Create(&step).Error; err != nil {
			return err
		}
		work.Attr = normalizeJSON(attr, "{}")
		return flowService.dispatchFromNode(ctx, tx, graph, work, nodeOperators, node.ID, logic, step.ID, operator, attr, depth+1)
	}
}

func (flowService *FlowService) tryCompleteMergeNode(ctx context.Context, tx *gorm.DB, graph *runtimeGraph, work *model.TransitionExample, mergeNode model.Node, fromStepID uint, operator uint, attr datatypes.JSON) (bool, string, *model.TransitionExampleStep, error) {
	var mergeDoneCount int64
	err := tx.Model(&model.TransitionExampleStep{}).
		Where("work_uuid = ? AND round = ? AND node_id = ? AND status = ?", work.WorkUUID, work.Round, mergeNode.ID, model.StepStatusDone).
		Count(&mergeDoneCount).Error
	if err != nil {
		return false, "", nil, err
	}
	if mergeDoneCount > 0 {
		return false, "", nil, nil
	}

	incoming := graph.Incoming[mergeNode.ID]
	if len(incoming) == 0 {
		step := flowService.newStepByNode(*work, mergeNode, fromStepID)
		step.Status = model.StepStatusDone
		step.Action = model.StepActionSystem
		step.Operator = operator
		step.Attr = normalizeJSON(attr, "{}")
		if cErr := tx.Create(&step).Error; cErr != nil {
			return false, "", nil, cErr
		}
		return true, "", &step, nil
	}

	sourceSet := map[string]struct{}{}
	for _, edge := range incoming {
		sourceSet[edge.SourceID] = struct{}{}
	}
	sourceIDs := make([]string, 0, len(sourceSet))
	for nodeID := range sourceSet {
		sourceIDs = append(sourceIDs, nodeID)
	}
	sort.Strings(sourceIDs)

	var activeCount int64
	err = tx.Model(&model.TransitionExampleStep{}).
		Where("work_uuid = ? AND round = ? AND node_id IN ? AND status = ?", work.WorkUUID, work.Round, sourceIDs, model.StepStatusActive).
		Count(&activeCount).Error
	if err != nil {
		return false, "", nil, err
	}
	if activeCount > 0 {
		return false, "", nil, nil
	}

	var doneSteps []model.TransitionExampleStep
	err = tx.Where("work_uuid = ? AND round = ? AND node_id IN ? AND status IN ?", work.WorkUUID, work.Round, sourceIDs, []string{model.StepStatusDone, model.StepStatusRejected, model.StepStatusSkipped}).
		Order("id asc").
		Find(&doneSteps).Error
	if err != nil {
		return false, "", nil, err
	}
	latestDone := map[string]model.TransitionExampleStep{}
	for _, s := range doneSteps {
		if v, ok := latestDone[s.NodeID]; !ok || s.ID > v.ID {
			latestDone[s.NodeID] = s
		}
	}
	// A decision branch that was not selected never creates a step. Once no
	// incoming branch is active, only branches that actually ran can be
	// required by this merge node; otherwise a conditional flow waits forever
	// for a branch that was skipped by design.
	if len(latestDone) == 0 {
		return false, "", nil, nil
	}

	logicList := make([]string, 0, len(latestDone))
	for _, sourceID := range sourceIDs {
		step, ok := latestDone[sourceID]
		if !ok {
			continue
		}
		if l := strings.TrimSpace(step.Logic); l != "" {
			logicList = append(logicList, l)
		}
	}
	mergedLogic := strings.Join(logicList, ",")

	step := flowService.newStepByNode(*work, mergeNode, fromStepID)
	step.Status = model.StepStatusDone
	step.Action = model.StepActionSystem
	step.Operator = operator
	step.Logic = mergedLogic
	step.Attr = normalizeJSON(attr, "{}")
	if cErr := tx.Create(&step).Error; cErr != nil {
		return false, "", nil, cErr
	}
	return true, mergedLogic, &step, nil
}

func (flowService *FlowService) selectNextEdges(node model.Node, edges []runtimeEdge, logic string, attr datatypes.JSON) ([]runtimeEdge, error) {
	switch node.Shape {
	case model.PARALLEL_NODE:
		if len(edges) == 0 {
			return nil, nil
		}
		return edges, nil
	case model.DECISION_NODE:
		if len(edges) == 0 {
			return nil, nil
		}
		logic = strings.TrimSpace(logic)
		if logic != "" {
			for _, edge := range edges {
				if strings.TrimSpace(edge.Logic) == logic {
					return []runtimeEdge{edge}, nil
				}
			}
			return nil, fmt.Errorf("决策节点[%s]未匹配到逻辑值[%s]", node.ID, logic)
		}

		var defaultEdges []runtimeEdge
		var matchedExpressionEdges []runtimeEdge
		for _, edge := range edges {
			expression := strings.TrimSpace(edge.Expression)
			if expression != "" {
				matched, evalErr := evaluateConditionExpression(expression, attr)
				if evalErr != nil {
					return nil, fmt.Errorf("决策节点[%s]条件表达式[%s]执行失败: %w", node.ID, expression, evalErr)
				}
				if matched {
					matchedExpressionEdges = append(matchedExpressionEdges, edge)
				}
				continue
			}
			if strings.TrimSpace(edge.Logic) == "" {
				defaultEdges = append(defaultEdges, edge)
			}
		}

		if len(matchedExpressionEdges) == 1 {
			return matchedExpressionEdges, nil
		}
		if len(matchedExpressionEdges) > 1 {
			return nil, fmt.Errorf("决策节点[%s]命中多个条件表达式分支，请保证表达式互斥", node.ID)
		}
		if len(defaultEdges) == 1 {
			return defaultEdges, nil
		}
		if len(defaultEdges) > 1 {
			return nil, fmt.Errorf("决策节点[%s]存在多个默认分支", node.ID)
		}
		if len(edges) == 1 {
			return edges, nil
		}
		return nil, fmt.Errorf("决策节点[%s]未命中分支，请传入logic或配置默认分支", node.ID)
	default:
		if len(edges) == 0 {
			return nil, nil
		}
		if len(edges) > 1 {
			return nil, fmt.Errorf("节点[%s]存在多个出口，请使用并行节点或决策节点", node.ID)
		}
		return []runtimeEdge{edges[0]}, nil
	}
}

func (flowService *FlowService) resolveActiveStep(tx *gorm.DB, work model.TransitionExample, stepID uint, nodeID string) (model.TransitionExampleStep, error) {
	var step model.TransitionExampleStep
	if stepID != 0 {
		err := tx.Where("id = ? AND work_uuid = ?", stepID, work.WorkUUID).First(&step).Error
		if err != nil {
			return step, err
		}
		if step.Round != work.Round {
			return step, errors.New("当前步骤不在实例当前轮次")
		}
		if step.Status != model.StepStatusActive {
			return step, errors.New("当前步骤不是活动状态")
		}
		if nodeID != "" && nodeID != step.NodeID {
			return step, errors.New("节点ID与步骤不匹配")
		}
		return step, nil
	}

	query := tx.Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusActive)
	if nodeID != "" {
		query = query.Where("node_id = ?", nodeID)
	}
	var activeSteps []model.TransitionExampleStep
	if err := query.Order("id asc").Find(&activeSteps).Error; err != nil {
		return step, err
	}
	if len(activeSteps) == 0 {
		return step, errors.New("没有可办理的活动节点")
	}
	if len(activeSteps) > 1 {
		return step, errors.New("存在多个活动节点，请传入stepID")
	}
	return activeSteps[0], nil
}

func (flowService *FlowService) resolveRollbackTargetStep(tx *gorm.DB, work model.TransitionExample, targetStepID uint, currentStepID uint) (model.TransitionExampleStep, error) {
	var target model.TransitionExampleStep
	if targetStepID != 0 {
		err := tx.Where("id = ? AND work_uuid = ?", targetStepID, work.WorkUUID).First(&target).Error
		if err != nil {
			return target, err
		}
		if target.ID == currentStepID {
			return target, errors.New("不能回退到当前节点")
		}
		if target.Status == model.StepStatusActive {
			return target, errors.New("目标步骤仍处于活动状态")
		}
		return target, nil
	}

	query := tx.Model(new(model.TransitionExampleStep)).Where(
		"work_uuid = ? AND id < ? AND node_shape = ? AND status IN ?",
		work.WorkUUID, currentStepID, model.EVENT_NODE,
		[]string{model.StepStatusDone, model.StepStatusRejected},
	)
	if candidate, exists, err := findOrderedStep(query, "id desc"); err != nil {
		return target, err
	} else if exists {
		return candidate, nil
	}

	query = tx.Model(new(model.TransitionExampleStep)).Where(
		"work_uuid = ? AND id < ? AND status IN ?", work.WorkUUID, currentStepID,
		[]string{model.StepStatusDone, model.StepStatusRejected},
	)
	if candidate, exists, err := findOrderedStep(query, "id desc"); err != nil {
		return target, err
	} else if exists {
		return candidate, nil
	}
	return target, errors.New("没有可回退的历史步骤")
}

func (flowService *FlowService) refreshWorkState(tx *gorm.DB, work *model.TransitionExample) error {
	var activeSteps []model.TransitionExampleStep
	err := tx.Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusActive).
		Order("id asc").
		Find(&activeSteps).Error
	if err != nil {
		return err
	}

	activeNodeSet := map[string]struct{}{}
	for _, step := range activeSteps {
		activeNodeSet[step.NodeID] = struct{}{}
	}
	activeNodeIDs := make([]string, 0, len(activeNodeSet))
	for nodeID := range activeNodeSet {
		activeNodeIDs = append(activeNodeIDs, nodeID)
	}
	sort.Strings(activeNodeIDs)
	work.CurrentNodeIDs = mustJSON(activeNodeIDs)

	if len(activeNodeIDs) > 0 {
		work.Status = model.WorkStatusRunning
	} else if work.Status == model.WorkStatusRunning {
		var failEndCount int64
		err = tx.Model(&model.TransitionExampleStep{}).
			Where("work_uuid = ? AND round = ? AND node_shape = ? AND status = ?", work.WorkUUID, work.Round, model.END_FAIL_NODE, model.StepStatusDone).
			Count(&failEndCount).Error
		if err != nil {
			return err
		}
		if failEndCount > 0 {
			work.Status = model.WorkStatusRejected
		} else {
			var successEndCount int64
			err = tx.Model(&model.TransitionExampleStep{}).
				Where("work_uuid = ? AND round = ? AND node_shape IN ? AND status = ?", work.WorkUUID, work.Round, []string{model.END_NODE, model.END_SUCCESS_NODE}, model.StepStatusDone).
				Count(&successEndCount).Error
			if err != nil {
				return err
			}
			if successEndCount > 0 {
				work.Status = model.WorkStatusCompleted
			}
		}
	}

	if work.Status == model.WorkStatusRunning {
		var rejectedCount int64
		err = tx.Model(&model.TransitionExampleStep{}).
			Where("work_uuid = ? AND round = ? AND status = ?", work.WorkUUID, work.Round, model.StepStatusRejected).
			Count(&rejectedCount).Error
		if err != nil {
			return err
		}
		if rejectedCount > 0 && len(activeNodeIDs) == 0 {
			work.Status = model.WorkStatusRejected
		}
	}

	if work.Status != model.WorkStatusRunning && work.FinishedAt == nil {
		now := time.Now().UTC()
		work.FinishedAt = &now
	}
	if work.Status != model.WorkStatusRunning {
		work.BizActiveKey = nil
	}
	if (work.Status == model.WorkStatusCompleted || work.Status == model.WorkStatusRejected) &&
		work.OutcomeNotifyState == "" {
		work.OutcomeNotifyState = model.NotifyStatePending
		work.OutcomeNotifyMessageID = 0
		work.OutcomeNotifyAttempt = 0
		work.OutcomeNotifyNextRetryAt = nil
		work.OutcomeNotifyLeaseOwner = ""
		work.OutcomeNotifyLeaseUntil = nil
		work.OutcomeNotifyLastError = ""
	}
	updates := map[string]any{
		"version":                      gorm.Expr("version + 1"),
		"operator":                     work.Operator,
		"status":                       work.Status,
		"round":                        work.Round,
		"current_node_ids":             work.CurrentNodeIDs,
		"attr":                         work.Attr,
		"finished_at":                  work.FinishedAt,
		"biz_active_key":               work.BizActiveKey,
		"outcome_notify_state":         work.OutcomeNotifyState,
		"outcome_notify_message_id":    work.OutcomeNotifyMessageID,
		"outcome_notify_attempt":       work.OutcomeNotifyAttempt,
		"outcome_notify_next_retry_at": work.OutcomeNotifyNextRetryAt,
		"outcome_notify_lease_owner":   work.OutcomeNotifyLeaseOwner,
		"outcome_notify_lease_until":   work.OutcomeNotifyLeaseUntil,
		"outcome_notify_last_error":    work.OutcomeNotifyLastError,
	}
	ctx := context.Background()
	if tx.Statement != nil && tx.Statement.Context != nil {
		ctx = tx.Statement.Context
	}
	result := tx.WithContext(datascope.WithSystem(ctx)).Model(new(model.TransitionExample)).
		Where("id = ? AND version = ?", work.ID, work.Version).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrFlowWorkConflict
	}
	work.Version++
	return nil
}

func (flowService *FlowService) newStepByNode(work model.TransitionExample, node model.Node, fromStepID uint) model.TransitionExampleStep {
	title := strings.TrimSpace(node.Data.Title)
	if title == "" {
		title = node.Shape
	}
	return model.TransitionExampleStep{
		FlowUUID:           work.FlowUUID,
		WorkUUID:           work.WorkUUID,
		WorkType:           work.WorkType,
		NodeID:             node.ID,
		NodeTitle:          title,
		NodeShape:          node.Shape,
		FromStepID:         fromStepID,
		Round:              work.Round,
		Assignee:           uintSliceJSON(nil),
		AllowRollback:      node.Data.AllowRollback,
		FormSchema:         normalizeJSON(node.Data.FormSchema, "{}"),
		FormRef:            normalizeJSON(node.Data.FormRef, "{}"),
		Attr:               normalizeJSON(nil, "{}"),
		SignMode:           defaultString(node.Data.SignMode, "any"),
		RequiredCount:      node.Data.RequiredCount,
		RejectMode:         defaultString(node.Data.RejectMode, "any"),
		RejectPolicy:       defaultString(node.Data.RejectPolicy, "to_prev"),
		RejectTargetNodeID: strings.TrimSpace(node.Data.RejectTargetNodeID),
		AllowAddSign:       node.Data.AllowAddSign,
		AllowTransfer:      node.Data.AllowTransfer,
		CCCanComment:       node.Data.CCCanComment,
		DueAt:              dueAtFromMinutes(node.Data.TimeoutMinutes),
	}
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func dueAtFromMinutes(minutes int) *time.Time {
	if minutes <= 0 {
		return nil
	}
	dueAt := time.Now().UTC().Add(time.Duration(minutes) * time.Minute)
	return &dueAt
}

func (flowService *FlowService) resolveNodeAssignees(ctx context.Context, work model.TransitionExample, node model.Node, nodeOperators map[string][]uint) ([]uint, error) {
	startAssignIDs := []uint{}
	if ids, ok := nodeOperators[node.ID]; ok && len(ids) > 0 {
		startAssignIDs = uniqueUint(ids)
	}
	mode := strings.ToLower(strings.TrimSpace(node.Data.AssigneeMode))

	// initiator 模式：最优先用发起人本人
	if mode == "initiator" {
		if work.Starter != 0 {
			return []uint{work.Starter}, nil
		}
		// 兜底：尝试用配置的来源
	}

	// 第 1 优先级：发起时通过 nodeOperators 覆盖（仍是 []uint，最高优先级）
	if len(startAssignIDs) > 0 {
		return startAssignIDs, nil
	}

	// 第 2 优先级：设计期配置的办理人来源（AssigneeScope 优先，老数据 fallback 到 Assignee）
	scope := parseAssigneeScope(node.Data.AssigneeScope)
	if scope == nil {
		// 老数据兼容：AssigneeScope 为空 → 用 Assignee 字段构造 user 来源
		configuredIDs := parseUintSlice(node.Data.Assignee)
		if len(configuredIDs) > 0 {
			return configuredIDs, nil
		}
	} else {
		// 新数据：按来源类型展开（组织维度会查 sys_* 表）
		ids, err := flowService.expandAssigneeScope(ctx, *scope, work.Starter)
		if err != nil {
			return nil, fmt.Errorf("节点[%s]办理人解析失败: %w", node.ID, err)
		}
		if len(ids) > 0 {
			return ids, nil
		}
	}

	// 第 3 优先级：兜底发起人本人
	if work.Starter != 0 {
		return []uint{work.Starter}, nil
	}
	return nil, fmt.Errorf("节点[%s]未配置任何办理人", node.ID)
}

func (flowService *FlowService) ensureOperatorAllowed(ctx context.Context, tx *gorm.DB, step model.TransitionExampleStep, operator uint) error {
	if tx == nil || step.ID == 0 || operator == 0 {
		return errors.New("办理任务参数不完整")
	}
	var count int64
	err := tx.WithContext(ctx).Model(new(model.FlowTask)).
		Where("step_id = ? AND assignee_id = ? AND task_type = ? AND status = ?", step.ID, operator, model.TaskTypeApprove, model.TaskStatusPending).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("用户ID=%d没有当前节点的待办任务", operator)
	}
	return nil
}
