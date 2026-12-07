package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
)

const (
	checkupLevelError   = "error"
	checkupLevelWarning = "warning"
)

type CheckupService struct{}

func (s *CheckupService) GetGraphIssues(
	ctx context.Context,
	info model.CheckupSearch,
) ([]model.CheckupIssue, int64, error) {
	flows, err := manageableFlows(ctx, info.FlowUUID)
	if err != nil {
		return nil, 0, err
	}
	issues := make([]model.CheckupIssue, 0)
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	for _, flow := range flows {
		if flow.DraftVersionID == 0 {
			issues = append(issues, graphCheckupIssue(
				flow, checkupLevelError, "missing_draft", "", "流程没有可编辑草稿版本",
			))
			continue
		}
		version, exists, findErr := findFlowVersionByID(db, flow.DraftVersionID)
		if findErr != nil {
			return nil, 0, findErr
		}
		if !exists {
			issues = append(issues, graphCheckupIssue(
				flow, checkupLevelError, "missing_draft", "", "流程草稿版本不存在",
			))
			continue
		}
		graph, graphErr := graphFromSnapshot(version.GraphSnapshot)
		if graphErr != nil {
			issues = append(issues, graphCheckupIssue(
				flow, checkupLevelError, "invalid_snapshot", "", "草稿图快照无效: "+graphErr.Error(),
			))
			continue
		}
		issues = append(issues, analyzeGraphIssues(flow, graph)...)
		if validationErr := (&FlowService{}).validateFormReferences(datascope.WithSystem(ctx), graph); validationErr != nil {
			issues = append(issues, graphCheckupIssue(
				flow, checkupLevelError, "invalid_form_reference", "", validationErr.Error(),
			))
		}
	}
	return filterAndPageCheckupIssues(issues, info), countFilteredCheckupIssues(issues, info), nil
}

func (s *CheckupService) GetRuntimeIssues(
	ctx context.Context,
	info model.CheckupSearch,
	now time.Time,
) ([]model.CheckupIssue, int64, error) {
	flows, err := manageableFlows(ctx, info.FlowUUID)
	if err != nil {
		return nil, 0, err
	}
	if len(flows) == 0 {
		return []model.CheckupIssue{}, 0, nil
	}
	flowByUUID := make(map[uuid.UUID]model.Flow, len(flows))
	flowUUIDs := make([]uuid.UUID, 0, len(flows))
	for _, flow := range flows {
		flowByUUID[flow.UUID] = flow
		flowUUIDs = append(flowUUIDs, flow.UUID)
	}

	works, err := visibleRuntimeWorks(ctx, flowUUIDs)
	if err != nil {
		return nil, 0, err
	}
	if len(works) == 0 {
		return []model.CheckupIssue{}, 0, nil
	}
	workByUUID := make(map[uuid.UUID]model.TransitionExample, len(works))
	workUUIDs := make([]uuid.UUID, 0, len(works))
	for _, work := range works {
		workByUUID[work.WorkUUID] = work
		workUUIDs = append(workUUIDs, work.WorkUUID)
	}

	tasks, err := runtimeCheckupTasks(datascope.WithSystem(ctx), workUUIDs)
	if err != nil {
		return nil, 0, err
	}
	issues := make([]model.CheckupIssue, 0)
	for _, task := range tasks {
		work, exists := workByUUID[task.WorkUUID]
		if !exists {
			continue
		}
		flow := flowByUUID[work.FlowUUID]
		if task.NotifyState == model.NotifyStateFailed {
			issues = append(issues, runtimeTaskIssue(
				flow, work, task, checkupLevelError, "notification_failed",
				"通知触发已达到最终失败状态: "+task.NotifyLastError, true,
			))
		}
		if task.NotifyLeaseOwner != "" && task.NotifyLeaseUntil != nil && !task.NotifyLeaseUntil.After(now) {
			issues = append(issues, runtimeTaskIssue(
				flow, work, task, checkupLevelWarning, "notification_lease_expired", "通知补偿租约已过期", false,
			))
		}
		if task.TimeoutLastError != "" {
			issues = append(issues, runtimeTaskIssue(
				flow, work, task, checkupLevelError, "timeout_action_failed",
				"超时动作执行失败: "+task.TimeoutLastError, false,
			))
		}
		if task.TimeoutLeaseOwner != "" && task.TimeoutLeaseUntil != nil && !task.TimeoutLeaseUntil.After(now) {
			issues = append(issues, runtimeTaskIssue(
				flow, work, task, checkupLevelWarning, "timeout_lease_expired", "超时处理租约已过期", false,
			))
		}
		if task.Status == model.TaskStatusPending && task.DueAt != nil && !task.DueAt.After(now) {
			issues = append(issues, runtimeTaskIssue(
				flow, work, task, checkupLevelWarning, "overdue_task", "待办任务已经超时且尚未完成处理", false,
			))
		}
	}

	systemDB := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	for _, work := range works {
		flow := flowByUUID[work.FlowUUID]
		if work.OutcomeNotifyState == model.NotifyStateFailed {
			issues = append(issues, runtimeWorkIssue(
				flow, work, checkupLevelError, "work_notification_failed",
				"流程结果通知已达到最终失败状态: "+work.OutcomeNotifyLastError, true,
			))
		}
		if work.OutcomeNotifyLeaseOwner != "" &&
			work.OutcomeNotifyLeaseUntil != nil &&
			!work.OutcomeNotifyLeaseUntil.After(now) {
			issues = append(issues, runtimeWorkIssue(
				flow, work, checkupLevelWarning, "work_notification_lease_expired",
				"流程结果通知补偿租约已过期", false,
			))
		}
		if work.Status != model.WorkStatusRunning {
			continue
		}
		var activeStepCount int64
		if err = systemDB.Model(new(model.TransitionExampleStep)).
			Where("work_uuid = ? AND status = ?", work.WorkUUID, model.StepStatusActive).
			Count(&activeStepCount).Error; err != nil {
			return nil, 0, err
		}
		var pendingTaskCount int64
		if err = systemDB.Model(new(model.FlowTask)).
			Where("work_uuid = ? AND status = ?", work.WorkUUID, model.TaskStatusPending).
			Count(&pendingTaskCount).Error; err != nil {
			return nil, 0, err
		}
		if activeStepCount == 0 && pendingTaskCount == 0 {
			issues = append(issues, model.CheckupIssue{
				ID: fmt.Sprintf("runtime:%s:stalled_work", work.WorkUUID), Scope: "runtime",
				Level: checkupLevelError, Type: "stalled_work", FlowUUID: flow.UUID, FlowName: flow.Name,
				WorkUUID: work.WorkUUID, Message: "运行中的实例没有活动步骤或待办任务",
				Link: "/flowCenter/work/" + work.WorkUUID.String(),
			})
		}
	}

	return filterAndPageCheckupIssues(issues, info), countFilteredCheckupIssues(issues, info), nil
}

func (s *CheckupService) RetryNotification(
	ctx context.Context,
	req model.RetryNotification,
) (model.NotificationRetryResult, error) {
	hasTask := req.TaskID != 0
	hasWork := req.WorkUUID != uuid.Nil
	if hasTask == hasWork {
		return model.NotificationRetryResult{}, errors.New("任务 ID 和实例 UUID 必须且只能提供一个")
	}
	if hasTask {
		return s.retryTaskNotification(ctx, req.TaskID)
	}
	return s.retryWorkNotification(ctx, req.WorkUUID)
}

func (s *CheckupService) retryTaskNotification(
	ctx context.Context,
	taskID uint,
) (model.NotificationRetryResult, error) {
	systemDB := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	task, exists, err := findTaskByID(systemDB, taskID)
	if err != nil {
		return model.NotificationRetryResult{}, err
	}
	if !exists {
		return model.NotificationRetryResult{}, errors.New("流程任务不存在")
	}
	work, visible, err := findWorkForManagement(global.KMA_DB.WithContext(ctx), task.WorkUUID)
	if err != nil {
		return model.NotificationRetryResult{}, err
	}
	if !visible {
		return model.NotificationRetryResult{}, ErrFlowPermissionDenied
	}
	if err = requireFlowPermission(ctx, work.FlowUUID, PermissionManage); err != nil {
		return model.NotificationRetryResult{}, err
	}
	if task.NotifyState != model.NotifyStateFailed {
		return model.NotificationRetryResult{}, errors.New("只有最终失败的通知任务可以重新补偿")
	}
	now := time.Now().UTC()
	result := systemDB.Model(new(model.FlowTask)).
		Where("id = ? AND notify_state = ?", task.ID, model.NotifyStateFailed).
		Updates(map[string]any{
			"notify_state":         model.NotifyStatePending,
			"notify_attempt":       0,
			"notify_next_retry_at": &now,
			"notify_lease_owner":   "",
			"notify_lease_until":   nil,
			"notify_last_error":    "",
		})
	if result.Error != nil {
		return model.NotificationRetryResult{}, result.Error
	}
	if result.RowsAffected != 1 {
		return model.NotificationRetryResult{}, errors.New("通知任务已被并发更新")
	}
	return model.NotificationRetryResult{
		Target: "task", TaskID: task.ID, WorkUUID: task.WorkUUID, State: model.NotifyStatePending,
	}, nil
}

func (s *CheckupService) retryWorkNotification(
	ctx context.Context,
	workUUID uuid.UUID,
) (model.NotificationRetryResult, error) {
	work, visible, err := findWorkForManagement(global.KMA_DB.WithContext(ctx), workUUID)
	if err != nil {
		return model.NotificationRetryResult{}, err
	}
	if !visible {
		return model.NotificationRetryResult{}, ErrFlowPermissionDenied
	}
	if err = requireFlowPermission(ctx, work.FlowUUID, PermissionManage); err != nil {
		return model.NotificationRetryResult{}, err
	}
	if work.OutcomeNotifyState != model.NotifyStateFailed {
		return model.NotificationRetryResult{}, errors.New("只有最终失败的流程结果通知可以重新补偿")
	}
	now := time.Now().UTC()
	result := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).Model(new(model.TransitionExample)).
		Where("id = ? AND outcome_notify_state = ?", work.ID, model.NotifyStateFailed).
		Updates(map[string]any{
			"outcome_notify_state":         model.NotifyStatePending,
			"outcome_notify_attempt":       0,
			"outcome_notify_next_retry_at": &now,
			"outcome_notify_lease_owner":   "",
			"outcome_notify_lease_until":   nil,
			"outcome_notify_last_error":    "",
		})
	if result.Error != nil {
		return model.NotificationRetryResult{}, result.Error
	}
	if result.RowsAffected != 1 {
		return model.NotificationRetryResult{}, errors.New("流程结果通知已被并发更新")
	}
	return model.NotificationRetryResult{
		Target: "work", WorkUUID: work.WorkUUID, State: model.NotifyStatePending,
	}, nil
}

func manageableFlows(ctx context.Context, filter uuid.UUID) ([]model.Flow, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok {
		return nil, errors.New("缺少数据权限身份")
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).Model(new(model.Flow))
	if filter != uuid.Nil {
		db = db.Where("kma_flow.uuid = ?", filter)
	}
	if !identity.IsSystem && identity.AuthorityID != 888 {
		db = db.Joins(
			"JOIN kma_flow_grants grant_row ON grant_row.flow_uuid = kma_flow.uuid AND grant_row.deleted_at IS NULL",
		).Where("grant_row.authority_id = ? AND grant_row.can_manage = ?", identity.AuthorityID, true)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil || count == 0 {
		return []model.Flow{}, err
	}
	var flows []model.Flow
	if err := db.Order("kma_flow.id ASC").Find(&flows).Error; err != nil {
		return nil, err
	}
	return flows, nil
}

func visibleRuntimeWorks(ctx context.Context, flowUUIDs []uuid.UUID) ([]model.TransitionExample, error) {
	db := global.KMA_DB.WithContext(ctx).Model(new(model.TransitionExample)).Where("flow_uuid IN ?", flowUUIDs)
	var count int64
	if err := db.Count(&count).Error; err != nil || count == 0 {
		return []model.TransitionExample{}, err
	}
	var works []model.TransitionExample
	if err := db.Order("id ASC").Find(&works).Error; err != nil {
		return nil, err
	}
	return works, nil
}

func runtimeCheckupTasks(ctx context.Context, workUUIDs []uuid.UUID) ([]model.FlowTask, error) {
	db := global.KMA_DB.WithContext(ctx).Model(new(model.FlowTask)).Where("work_uuid IN ?", workUUIDs)
	var count int64
	if err := db.Count(&count).Error; err != nil || count == 0 {
		return []model.FlowTask{}, err
	}
	var tasks []model.FlowTask
	if err := db.Order("id ASC").Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func analyzeGraphIssues(flow model.Flow, graph model.Graph) []model.CheckupIssue {
	issues := make([]model.CheckupIssue, 0)
	nodes := make(map[string]model.Node, len(graph.Nodes))
	outgoing := make(map[string][]string, len(graph.Nodes))
	starts := make([]string, 0, 1)
	for _, node := range graph.Nodes {
		nodes[node.ID] = node
		if node.Shape == model.START_NODE {
			starts = append(starts, node.ID)
		}
		if node.Shape == model.EVENT_NODE {
			if !eventNodeHasResolvableAssignee(node.Data) {
				issues = append(issues, graphCheckupIssue(
					flow, checkupLevelError, "no_assignee", node.ID, "人工节点没有可解析的办理人来源",
				))
			}
			if eventNodeUsesDefaultAdmin(node.Data) {
				issues = append(issues, graphCheckupIssue(
					flow, checkupLevelWarning, "default_admin_assignee", node.ID,
					"人工节点仍使用默认管理角色 888 作为办理人",
				))
			}
		}
	}
	for _, edge := range graph.Edges {
		if edge.Source == nil || edge.Target == nil {
			issues = append(issues, graphCheckupIssue(
				flow, checkupLevelError, "dangling_edge", "", "连线缺少起点或终点: "+edge.ID,
			))
			continue
		}
		source, sourceOK := nodes[edge.Source.Cell]
		_, targetOK := nodes[edge.Target.Cell]
		if !sourceOK || !targetOK {
			issues = append(issues, graphCheckupIssue(
				flow, checkupLevelError, "dangling_edge", "", "连线引用了不存在的节点: "+edge.ID,
			))
			continue
		}
		_ = source
		outgoing[edge.Source.Cell] = append(outgoing[edge.Source.Cell], edge.Target.Cell)
	}
	for nodeID, node := range nodes {
		if !model.IsEndNodeShape(node.Shape) && len(outgoing[nodeID]) == 0 {
			issues = append(issues, graphCheckupIssue(
				flow, checkupLevelError, "no_outgoing", nodeID, "非结束节点没有出口",
			))
		}
	}
	reachable := make(map[string]bool, len(nodes))
	queue := append([]string(nil), starts...)
	for len(queue) > 0 {
		nodeID := queue[0]
		queue = queue[1:]
		if reachable[nodeID] {
			continue
		}
		reachable[nodeID] = true
		queue = append(queue, outgoing[nodeID]...)
	}
	for nodeID := range nodes {
		if !reachable[nodeID] {
			issues = append(issues, graphCheckupIssue(
				flow, checkupLevelError, "unreachable_node", nodeID, "节点从开始节点不可达",
			))
		}
	}
	if err := (&FlowService{}).validateGraph(graph); err != nil {
		issues = append(issues, graphCheckupIssue(
			flow, checkupLevelError, "graph_validation", "", err.Error(),
		))
	}
	return issues
}

func eventNodeHasResolvableAssignee(data model.NodeData) bool {
	mode := strings.ToLower(strings.TrimSpace(data.AssigneeMode))
	if mode == "start" || mode == "initiator" {
		return true
	}
	scope := parseAssigneeScope(data.AssigneeScope)
	if scope == nil {
		return len(parseUintSlice(data.Assignee)) > 0
	}
	switch scope.Type {
	case "initiator", "starterDept", "starterDeptLeader", "starterDeptLeaderRecursive":
		return true
	case "user", "department", "position", "role", "deptLeader":
		return len(uniqueNonZeroUint(scope.IDs)) > 0
	default:
		return false
	}
}

func eventNodeUsesDefaultAdmin(data model.NodeData) bool {
	scope := parseAssigneeScope(data.AssigneeScope)
	if scope == nil || scope.Type != "role" {
		return false
	}
	for _, authorityID := range scope.IDs {
		if authorityID == 888 {
			return true
		}
	}
	return false
}

func graphCheckupIssue(
	flow model.Flow,
	level string,
	issueType string,
	nodeID string,
	message string,
) model.CheckupIssue {
	return model.CheckupIssue{
		ID: fmt.Sprintf("graph:%s:%s:%s", flow.UUID, issueType, nodeID), Scope: "graph",
		Level: level, Type: issueType, FlowUUID: flow.UUID, FlowName: flow.Name,
		NodeID: nodeID, Message: message,
		Link: "/flowCenter/definition/" + flow.UUID.String() + "?tab=design",
	}
}

func runtimeTaskIssue(
	flow model.Flow,
	work model.TransitionExample,
	task model.FlowTask,
	level string,
	issueType string,
	message string,
	retryable bool,
) model.CheckupIssue {
	return model.CheckupIssue{
		ID: fmt.Sprintf("runtime:%d:%s", task.ID, issueType), Scope: "runtime",
		Level: level, Type: issueType, FlowUUID: flow.UUID, FlowName: flow.Name,
		WorkUUID: work.WorkUUID, TaskID: task.ID, Message: message, Retryable: retryable,
		Link: "/flowCenter/work/" + work.WorkUUID.String(),
	}
}

func runtimeWorkIssue(
	flow model.Flow,
	work model.TransitionExample,
	level string,
	issueType string,
	message string,
	retryable bool,
) model.CheckupIssue {
	return model.CheckupIssue{
		ID: fmt.Sprintf("runtime:%s:%s", work.WorkUUID, issueType), Scope: "runtime",
		Level: level, Type: issueType, FlowUUID: flow.UUID, FlowName: flow.Name,
		WorkUUID: work.WorkUUID, Message: message, Retryable: retryable,
		Link: "/flowCenter/work/" + work.WorkUUID.String(),
	}
}

func countFilteredCheckupIssues(issues []model.CheckupIssue, info model.CheckupSearch) int64 {
	return int64(len(filterCheckupIssues(issues, info)))
}

func filterAndPageCheckupIssues(
	issues []model.CheckupIssue,
	info model.CheckupSearch,
) []model.CheckupIssue {
	filtered := filterCheckupIssues(issues, info)
	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].Level != filtered[j].Level {
			return filtered[i].Level == checkupLevelError
		}
		if filtered[i].FlowName != filtered[j].FlowName {
			return filtered[i].FlowName < filtered[j].FlowName
		}
		return filtered[i].ID < filtered[j].ID
	})
	limit, offset := info.LimitOffset()
	if limit == 0 || offset >= len(filtered) {
		if offset >= len(filtered) && offset > 0 {
			return []model.CheckupIssue{}
		}
		return filtered
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end]
}

func filterCheckupIssues(issues []model.CheckupIssue, info model.CheckupSearch) []model.CheckupIssue {
	level := strings.TrimSpace(info.Level)
	issueType := strings.TrimSpace(info.Type)
	keyword := strings.ToLower(strings.TrimSpace(info.Keyword))
	filtered := make([]model.CheckupIssue, 0, len(issues))
	for _, issue := range issues {
		if level != "" && issue.Level != level {
			continue
		}
		if issueType != "" && issue.Type != issueType {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(issue.FlowName+" "+issue.Message), keyword) {
			continue
		}
		filtered = append(filtered, issue)
	}
	return filtered
}
