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
	"gorm.io/gorm"
)

func (s *WorkService) GetStartableList(ctx context.Context) ([]model.StartableFlow, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 || identity.AuthorityID == 0 {
		return nil, errors.New("查询可发起流程需要登录用户身份")
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).
		Table("kma_flow AS flow").
		Joins("JOIN kma_flow_version AS version ON version.id = flow.current_version_id AND version.deleted_at IS NULL").
		Where("flow.deleted_at IS NULL AND flow.enabled = ? AND version.status = ?", true, model.VersionStatusPublished)
	if identity.AuthorityID != 888 {
		db = db.Joins("JOIN kma_flow_grants AS start_grant ON start_grant.flow_uuid = flow.uuid AND start_grant.deleted_at IS NULL").
			Where("start_grant.authority_id = ? AND (start_grant.can_start = ? OR start_grant.can_manage = ?)", identity.AuthorityID, true, true)
	}
	var flows []model.Flow
	if err := db.Select("flow.*").Order("flow.category asc, flow.name asc, flow.id asc").Find(&flows).Error; err != nil {
		return nil, err
	}
	if len(flows) == 0 {
		return []model.StartableFlow{}, nil
	}
	versionIDs := make([]uint, 0, len(flows))
	for _, flow := range flows {
		versionIDs = append(versionIDs, flow.CurrentVersionID)
	}
	var versions []model.FlowVersion
	if err := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).
		Where("id IN ? AND status = ?", versionIDs, model.VersionStatusPublished).
		Find(&versions).Error; err != nil {
		return nil, err
	}
	versionByID := make(map[uint]model.FlowVersion, len(versions))
	for _, version := range versions {
		versionByID[version.ID] = version
	}
	result := make([]model.StartableFlow, 0, len(flows))
	for _, flow := range flows {
		version, exists := versionByID[flow.CurrentVersionID]
		if !exists {
			return nil, fmt.Errorf("流程[%s]的当前发布版本不存在", flow.Name)
		}
		graph, err := graphFromSnapshot(version.GraphSnapshot)
		if err != nil {
			return nil, fmt.Errorf("流程[%s]的发布版本快照无效: %w", flow.Name, err)
		}
		formNode, exists, err := resolveStartFormNode(graph)
		if err != nil {
			return nil, fmt.Errorf("流程[%s]的发布版本图无效: %w", flow.Name, err)
		}
		startForm := model.RuntimeForm{
			Source: inlineFormSource, Schema: []byte(`{}`), Options: []byte(`{}`),
		}
		if exists {
			startForm, err = resolveNodeRuntimeForm(ctx, formNode.Data)
			if err != nil {
				return nil, fmt.Errorf("流程[%s]的发起表单不可用: %w", flow.Name, err)
			}
		}
		result = append(result, model.StartableFlow{
			UUID: flow.UUID, Name: flow.Name, Code: flow.Code, Category: flow.Category,
			Description: flow.Desc, VersionID: flow.CurrentVersionID,
			VersionNumber: version.VersionNumber, PublishedAt: version.PublishedAt,
			DefaultTimeoutMinutes: defaultProcessTimeoutMinutes(graph), StartForm: startForm,
			OperatorNodes: startOperatorNodes(graph),
		})
	}
	return result, nil
}

func startOperatorNodes(graph model.Graph) []model.StartOperatorNode {
	result := make([]model.StartOperatorNode, 0)
	for _, node := range graph.Nodes {
		if node.Shape != model.EVENT_NODE || !strings.EqualFold(strings.TrimSpace(node.Data.AssigneeMode), "start") {
			continue
		}
		title := strings.TrimSpace(node.Data.Title)
		if title == "" {
			title = node.ID
		}
		result = append(result, model.StartOperatorNode{
			NodeID: node.ID, Title: title, Required: !startNodeHasFallback(node),
		})
	}
	return result
}

func startNodeHasFallback(node model.Node) bool {
	scope := parseAssigneeScope(node.Data.AssigneeScope)
	if scope == nil {
		return len(uniqueNonZeroUint(parseUintSlice(node.Data.Assignee))) > 0
	}
	switch scope.Type {
	case "initiator", "starterDept", "starterDeptLeader", "starterDeptLeaderRecursive":
		return true
	default:
		return len(uniqueNonZeroUint(scope.IDs)) > 0
	}
}

func validateStartNodeOperators(graph model.Graph, operators map[string][]uint) error {
	for _, node := range startOperatorNodes(graph) {
		if node.Required && len(uniqueNonZeroUint(operators[node.NodeID])) == 0 {
			return fmt.Errorf("请为节点[%s]指定办理人", node.Title)
		}
	}
	return nil
}

func normalizeStartNodeOperators(graph model.Graph, operators map[string][]uint) map[string][]uint {
	result := make(map[string][]uint)
	for _, node := range startOperatorNodes(graph) {
		if ids := uniqueNonZeroUint(operators[node.NodeID]); len(ids) > 0 {
			result[node.NodeID] = ids
		}
	}
	return result
}

func startNodeOperatorUserIDs(operators map[string][]uint) []uint {
	result := make([]uint, 0)
	for _, ids := range operators {
		result = append(result, ids...)
	}
	return uniqueNonZeroUint(result)
}

func (s *WorkService) GetFlowOptions(ctx context.Context, view string) ([]model.FlowOption, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 || identity.AuthorityID == 0 {
		return nil, errors.New("查询实例流程选项需要登录用户身份")
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).
		Table("kma_flow AS flow").Where("flow.deleted_at IS NULL")
	switch strings.ToLower(strings.TrimSpace(view)) {
	case "", "related":
		db = db.Where(`EXISTS (
			SELECT 1 FROM kma_flow_transition_example AS work
			WHERE work.flow_uuid = flow.uuid
				AND work.deleted_at IS NULL
				AND (work.starter = ? OR EXISTS (
					SELECT 1 FROM kma_flow_task AS participant
					WHERE participant.work_uuid = work.work_uuid
						AND participant.assignee_id = ?
						AND participant.deleted_at IS NULL
				))
		)`, identity.UserID, identity.UserID)
	case "manage", "management":
		if identity.AuthorityID != 888 {
			db = db.Joins(
				"JOIN kma_flow_grants AS access_grant ON access_grant.flow_uuid = flow.uuid AND access_grant.deleted_at IS NULL",
			).Where(
				"access_grant.authority_id = ? AND (access_grant.can_view = ? OR access_grant.can_edit = ? OR access_grant.can_manage = ?)",
				identity.AuthorityID, true, true, true,
			)
		}
	default:
		return nil, errors.New("实例流程选项视角必须为 related 或 management")
	}
	var options []model.FlowOption
	err := db.Select("flow.uuid, flow.name, flow.code, flow.category").
		Order("flow.category asc, flow.name asc, flow.id asc").Find(&options).Error
	return options, err
}

func (s *WorkService) GetList(ctx context.Context, info model.WorkSearch) ([]model.WorkListItem, int64, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return nil, 0, errors.New("查询实例列表需要登录用户身份")
	}
	view := strings.ToLower(strings.TrimSpace(info.View))
	var db *gorm.DB
	switch view {
	case "", "related":
		db = global.KMA_DB.WithContext(datascope.WithSystem(ctx)).Model(new(model.TransitionExample)).
			Where(`starter = ? OR EXISTS (
				SELECT 1 FROM kma_flow_task AS participant
				WHERE participant.work_uuid = kma_flow_transition_example.work_uuid
					AND participant.assignee_id = ?
					AND participant.deleted_at IS NULL
			)`, identity.UserID, identity.UserID)
	case "manage", "management":
		db = global.KMA_DB.WithContext(ctx).Model(new(model.TransitionExample))
		if identity.AuthorityID != 888 {
			db = db.Where(`EXISTS (
				SELECT 1 FROM kma_flow_grants AS management_grant
				WHERE management_grant.flow_uuid = kma_flow_transition_example.flow_uuid
					AND management_grant.authority_id = ?
					AND (management_grant.can_view = ? OR management_grant.can_edit = ? OR management_grant.can_manage = ?)
					AND management_grant.deleted_at IS NULL
			)`, identity.AuthorityID, true, true, true)
		}
	default:
		return nil, 0, errors.New("实例列表视角必须为 related 或 management")
	}
	if info.FlowUUID != uuid.Nil {
		db = db.Where("flow_uuid = ?", info.FlowUUID)
	}
	if keyword := strings.TrimSpace(info.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("title LIKE ? OR serial_no LIKE ?", like, like)
	}
	if info.StarterID > 0 {
		db = db.Where("starter = ?", info.StarterID)
	}
	if info.DeptID > 0 {
		db = db.Where("dept_id = ?", info.DeptID)
	}
	if status := strings.TrimSpace(info.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	if urgency := strings.TrimSpace(info.Urgency); urgency != "" {
		db = db.Where("urgency = ?", urgency)
	}
	if nodeID := strings.TrimSpace(info.CurrentNodeID); nodeID != "" {
		db = db.Where("current_node_ids LIKE ?", "%\""+nodeID+"\"%")
	}
	if info.OnlyOverdue {
		db = db.Where("due_at IS NOT NULL AND due_at < ? AND status = ?", time.Now().UTC(), model.WorkStatusRunning)
	}
	if info.StartAt != nil {
		db = db.Where("created_at >= ?", info.StartAt)
	}
	if info.EndAt != nil {
		db = db.Where("created_at < ?", info.EndAt)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	limit, offset := info.LimitOffset()
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	var works []model.TransitionExample
	if err := db.Order("id desc").Find(&works).Error; err != nil {
		return nil, 0, err
	}
	items, err := hydrateWorkListItems(ctx, works, view == "manage" || view == "management")
	return items, total, err
}

func (s *WorkService) GetDetail(ctx context.Context, workUUID uuid.UUID) (model.WorkDetail, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return model.WorkDetail{}, errors.New("查询实例详情需要登录用户身份")
	}
	work, _, err := accessibleWork(ctx, workUUID, identity)
	if err != nil {
		return model.WorkDetail{}, err
	}
	systemDB := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	flow, exists, err := findFlowByUUID(systemDB, work.FlowUUID)
	if err != nil {
		return model.WorkDetail{}, err
	}
	if !exists {
		return model.WorkDetail{}, errors.New("实例所属流程不存在")
	}
	graph, err := graphForWorkDetail(ctx, work)
	if err != nil {
		return model.WorkDetail{}, err
	}
	var steps []model.TransitionExampleStep
	if err = systemDB.Where("work_uuid = ?", work.WorkUUID).Order("id asc").Find(&steps).Error; err != nil {
		return model.WorkDetail{}, err
	}
	var tasks []model.FlowTask
	if err = systemDB.Where("work_uuid = ?", work.WorkUUID).Order("id asc").Find(&tasks).Error; err != nil {
		return model.WorkDetail{}, err
	}
	runtimeForms := make(map[uint]model.RuntimeForm, len(steps))
	for _, step := range steps {
		runtimeForm, resolveErr := resolveStepRuntimeForm(ctx, step)
		if resolveErr != nil {
			return model.WorkDetail{}, fmt.Errorf("步骤[%s]的运行时表单不可用: %w", step.NodeTitle, resolveErr)
		}
		runtimeForms[step.ID] = runtimeForm
	}
	actions, err := allowedWorkActions(ctx, identity, work, steps, tasks)
	if err != nil {
		return model.WorkDetail{}, err
	}
	return model.WorkDetail{
		Work: work, Flow: flow, Graph: graph, Steps: steps, Tasks: tasks,
		RuntimeForms: runtimeForms, AllowedActions: actions,
	}, nil
}

func (s *WorkService) GetTimeline(ctx context.Context, workUUID uuid.UUID) ([]model.TimelineItem, error) {
	detail, err := s.GetDetail(ctx, workUUID)
	if err != nil {
		return nil, err
	}
	items := make([]model.TimelineItem, 0, len(detail.Steps)+len(detail.Tasks))
	stepByID := make(map[uint]model.TransitionExampleStep, len(detail.Steps))
	for _, step := range detail.Steps {
		stepByID[step.ID] = step
		if strings.TrimSpace(step.Action) == "" {
			if step.LastRemindAt == nil {
				continue
			}
		} else {
			at := step.CreatedAt
			if !step.UpdatedAt.IsZero() {
				at = step.UpdatedAt
			}
			items = append(items, model.TimelineItem{
				ID: fmt.Sprintf("step-%d", step.ID), Kind: "step", Action: step.Action,
				Title: step.NodeTitle, Comment: step.Comment, OperatorID: step.Operator, StepID: step.ID, CreatedAt: at,
			})
		}
		if step.LastRemindAt != nil {
			comment := strings.TrimSpace(step.LastRemindComment)
			if comment == "" {
				comment = fmt.Sprintf("已催办 %d 次", step.RemindCount)
			}
			items = append(items, model.TimelineItem{
				ID: fmt.Sprintf("step-%d-urge", step.ID), Kind: "system", Action: "urge",
				Title: step.NodeTitle, Comment: comment, OperatorID: step.LastRemindBy,
				StepID: step.ID, CreatedAt: *step.LastRemindAt,
			})
		}
	}
	taskByID := make(map[uint]model.FlowTask, len(detail.Tasks))
	for _, task := range detail.Tasks {
		taskByID[task.ID] = task
	}
	for _, task := range detail.Tasks {
		step := stepByID[task.StepID]
		title := step.NodeTitle
		if title == "" {
			title = task.NodeID
		}
		if task.TaskType == model.TaskTypeCC {
			items = append(items, model.TimelineItem{
				ID: fmt.Sprintf("task-%d-cc", task.ID), Kind: "task", Action: "cc",
				Title: title, Comment: task.Comment, OperatorID: detail.Work.Starter,
				TaskID: task.ID, StepID: task.StepID, CreatedAt: task.CreatedAt,
			})
		}
		if task.Source == model.TaskSourceAddSignBefore || task.Source == model.TaskSourceAddSignAfter {
			source := taskByID[task.SourceTaskID]
			items = append(items, model.TimelineItem{
				ID: fmt.Sprintf("task-%d-add-sign", task.ID), Kind: "task", Action: model.TaskActionAddSign,
				Title: title, Comment: task.Comment, OperatorID: source.AssigneeID,
				TaskID: task.ID, StepID: task.StepID, CreatedAt: task.CreatedAt,
			})
		}
		if task.Source == model.TaskSourceDelegate {
			source := taskByID[task.SourceTaskID]
			items = append(items, model.TimelineItem{
				ID: fmt.Sprintf("task-%d-delegate", task.ID), Kind: "task", Action: "delegate",
				Title: title, Comment: task.Comment, OperatorID: source.AssigneeID,
				TaskID: task.ID, StepID: task.StepID, CreatedAt: task.CreatedAt,
			})
		}
		if strings.TrimSpace(task.Action) != "" {
			at := task.CreatedAt
			if task.FinishedAt != nil {
				at = *task.FinishedAt
			}
			items = append(items, model.TimelineItem{
				ID: fmt.Sprintf("task-%d-action", task.ID), Kind: "task", Action: task.Action,
				Title: title, Comment: task.Comment, OperatorID: task.AssigneeID,
				TaskID: task.ID, StepID: task.StepID, CreatedAt: at,
			})
		}
		if message := strings.TrimSpace(task.NotifyLastError); message != "" {
			items = append(items, model.TimelineItem{
				ID: fmt.Sprintf("task-%d-notification-error", task.ID), Kind: "system", Action: "notification_error",
				Title: title, Comment: message, TaskID: task.ID, StepID: task.StepID, CreatedAt: task.UpdatedAt,
			})
		}
		if message := strings.TrimSpace(task.TimeoutLastError); message != "" {
			items = append(items, model.TimelineItem{
				ID: fmt.Sprintf("task-%d-timeout-error", task.ID), Kind: "system", Action: "timeout_error",
				Title: title, Comment: message, TaskID: task.ID, StepID: task.StepID, CreatedAt: task.UpdatedAt,
			})
		}
	}
	var comments []model.FlowTaskComment
	if err = global.KMA_DB.WithContext(datascope.WithSystem(ctx)).
		Where("work_uuid = ?", detail.Work.WorkUUID).
		Order("created_at asc, id asc").Find(&comments).Error; err != nil {
		return nil, err
	}
	for _, comment := range comments {
		step := stepByID[comment.StepID]
		title := step.NodeTitle
		if title == "" {
			title = "抄送留言"
		}
		items = append(items, model.TimelineItem{
			ID: fmt.Sprintf("task-comment-%d", comment.ID), Kind: "task", Action: "cc_comment",
			Title: title, Comment: comment.Content, OperatorID: comment.UserID,
			TaskID: comment.TaskID, StepID: comment.StepID, CreatedAt: comment.CreatedAt,
		})
	}
	if message := strings.TrimSpace(detail.Work.OutcomeNotifyLastError); message != "" {
		at := detail.Work.CreatedAt
		if !detail.Work.UpdatedAt.IsZero() {
			at = detail.Work.UpdatedAt
		}
		items = append(items, model.TimelineItem{
			ID: "work-outcome-notification-error", Kind: "system", Action: "outcome_notification_error",
			Title: detail.Work.Title, Comment: message, CreatedAt: at,
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].ID < items[j].ID
		}
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
	return items, nil
}

func accessibleWork(ctx context.Context, workUUID uuid.UUID, identity *datascope.Identity) (model.TransitionExample, bool, error) {
	systemDB := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	work, exists, err := findWorkForParticipant(systemDB, workUUID)
	if err != nil {
		return work, false, err
	}
	if !exists {
		return work, false, errors.New("流程实例不存在")
	}
	if work.Starter == identity.UserID {
		return work, false, nil
	}
	var participantCount int64
	if err = systemDB.Model(new(model.FlowTask)).
		Where("work_uuid = ? AND assignee_id = ?", workUUID, identity.UserID).
		Count(&participantCount).Error; err != nil {
		return work, false, err
	}
	if participantCount > 0 {
		return work, false, nil
	}
	visible, managementExists, err := findWorkForManagement(global.KMA_DB.WithContext(ctx), workUUID)
	if err != nil {
		return work, false, err
	}
	if !managementExists {
		return work, false, ErrFlowPermissionDenied
	}
	allowed, err := (&GrantService{}).HasPermission(ctx, visible.FlowUUID, PermissionView)
	if err != nil || !allowed {
		return work, false, ErrFlowPermissionDenied
	}
	return visible, true, nil
}

func graphForWorkDetail(ctx context.Context, work model.TransitionExample) (model.Graph, error) {
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	if work.FlowVersionID > 0 {
		version, exists, err := findFlowVersionByID(db, work.FlowVersionID)
		if err != nil {
			return model.Graph{}, err
		}
		if !exists {
			return model.Graph{}, errors.New("实例锁定版本不存在")
		}
		return graphFromSnapshot(version.GraphSnapshot)
	}
	graph, err := (&FlowService{}).FindGraph(datascope.WithSystem(ctx), work.FlowUUID.String())
	if err != nil {
		return model.Graph{}, err
	}
	return graph, nil
}

func allowedWorkActions(
	ctx context.Context,
	identity *datascope.Identity,
	work model.TransitionExample,
	steps []model.TransitionExampleStep,
	tasks []model.FlowTask,
) ([]model.AllowedAction, error) {
	stepByID := make(map[uint]model.TransitionExampleStep, len(steps))
	for _, step := range steps {
		stepByID[step.ID] = step
	}
	result := make([]model.AllowedAction, 0)
	seen := make(map[string]struct{})
	appendAction := func(action string, taskID uint) {
		key := fmt.Sprintf("%s:%d", action, taskID)
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		result = append(result, model.AllowedAction{Action: action, TaskID: taskID})
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	for _, task := range tasks {
		if task.AssigneeID != identity.UserID {
			continue
		}
		step := stepByID[task.StepID]
		taskActions, err := allowedTaskActions(db, work, step, task)
		if err != nil {
			return nil, err
		}
		for _, action := range taskActions {
			appendAction(action.Action, action.TaskID)
		}
	}
	processedCount := int64(0)
	if work.Status == model.WorkStatusRunning && work.Starter == identity.UserID {
		processed, err := countProcessedApprovalTasks(db, work.WorkUUID)
		if err != nil {
			return nil, err
		}
		processedCount = processed
	}
	for _, action := range workLevelActions(work, identity.UserID, processedCount, canManageVisibleWork(ctx, work.WorkUUID, work.FlowUUID)) {
		appendAction(action.Action, action.TaskID)
	}
	return result, nil
}

func workLevelActions(work model.TransitionExample, userID uint, processedCount int64, canManage bool) []model.AllowedAction {
	result := make([]model.AllowedAction, 0, 3)
	if work.Status != model.WorkStatusRunning {
		return result
	}
	seen := make(map[string]struct{}, 3)
	appendAction := func(action string) {
		if _, exists := seen[action]; exists {
			return
		}
		seen[action] = struct{}{}
		result = append(result, model.AllowedAction{Action: action})
	}
	if work.Starter == userID {
		appendAction("urge")
		if processedCount == 0 {
			appendAction("withdraw")
		}
	}
	if canManage {
		appendAction("urge")
		appendAction("cancel")
	}
	return result
}

func allowedTaskActions(
	db *gorm.DB,
	work model.TransitionExample,
	step model.TransitionExampleStep,
	task model.FlowTask,
) ([]model.AllowedAction, error) {
	result := make([]model.AllowedAction, 0, 4)
	appendAction := func(action string) {
		result = append(result, model.AllowedAction{Action: action, TaskID: task.ID})
	}
	if task.TaskType == model.TaskTypeCC {
		if task.Status == model.TaskStatusPending {
			appendAction("markRead")
		}
		if (task.Status == model.TaskStatusPending || task.Status == model.TaskStatusDone) && step.CCCanComment {
			appendAction("commentCc")
		}
		return result, nil
	}
	if work.Status != model.WorkStatusRunning || task.TaskType != model.TaskTypeApprove ||
		task.Status != model.TaskStatusPending || step.Status != model.StepStatusActive {
		return result, nil
	}
	if task.Source == model.TaskSourceAddSignAfter {
		ready, err := isAfterAddSignReady(db, task.SourceTaskID)
		if err != nil {
			return nil, err
		}
		if !ready {
			return result, nil
		}
	}
	if task.Source != model.TaskSourceAddSignBefore && task.Source != model.TaskSourceAddSignAfter {
		pendingBefore, err := countPendingAddSignChildren(db, task.ID, model.TaskSourceAddSignBefore)
		if err != nil {
			return nil, err
		}
		if pendingBefore > 0 {
			return result, nil
		}
	}
	appendAction("complete")
	isAddSignTask := task.Source == model.TaskSourceAddSignBefore || task.Source == model.TaskSourceAddSignAfter
	if !isAddSignTask && defaultString(step.SignMode, "any") == "any" && task.ClaimedAt == nil {
		appendAction("claim")
	}
	if !isAddSignTask && step.AllowTransfer {
		appendAction("transfer")
	}
	if !isAddSignTask && step.AllowAddSign {
		appendAction("addSign")
	}
	return result, nil
}

func countProcessedApprovalTasks(db *gorm.DB, workUUID uuid.UUID) (int64, error) {
	var count int64
	err := db.Model(new(model.FlowTask)).
		Where("work_uuid = ? AND task_type = ?", workUUID, model.TaskTypeApprove).
		Where("status IN ? OR claimed_at IS NOT NULL OR source IN ?",
			[]string{model.TaskStatusDone, model.TaskStatusTransferred, model.TaskStatusExpired},
			[]string{model.TaskSourceAddSignBefore, model.TaskSourceAddSignAfter, model.TaskSourceTransfer, model.TaskSourceDelegate}).
		Count(&count).Error
	return count, err
}

func canManageVisibleWork(ctx context.Context, workUUID, flowUUID uuid.UUID) bool {
	if _, exists, err := findWorkForManagement(global.KMA_DB.WithContext(ctx), workUUID); err != nil || !exists {
		return false
	}
	allowed, err := (&GrantService{}).HasPermission(ctx, flowUUID, PermissionManage)
	return err == nil && allowed
}

func hydrateWorkListItems(ctx context.Context, works []model.TransitionExample, includeManagementActions bool) ([]model.WorkListItem, error) {
	if len(works) == 0 {
		return []model.WorkListItem{}, nil
	}
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return nil, errors.New("加载实例列表动作需要登录用户身份")
	}
	flowUUIDs := make([]uuid.UUID, 0, len(works))
	workUUIDs := make([]uuid.UUID, 0, len(works))
	for _, work := range works {
		flowUUIDs = append(flowUUIDs, work.FlowUUID)
		workUUIDs = append(workUUIDs, work.WorkUUID)
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	var flows []model.Flow
	if err := db.Where("uuid IN ?", flowUUIDs).Find(&flows).Error; err != nil {
		return nil, err
	}
	flowNameByUUID := make(map[uuid.UUID]string, len(flows))
	for _, flow := range flows {
		flowNameByUUID[flow.UUID] = flow.Name
	}
	type processedTaskCount struct {
		WorkUUID       uuid.UUID `gorm:"column:work_uuid"`
		ProcessedCount int64     `gorm:"column:processed_count"`
	}
	var processedRows []processedTaskCount
	if err := db.Model(new(model.FlowTask)).
		Select("work_uuid, COUNT(*) AS processed_count").
		Where("work_uuid IN ? AND task_type = ?", workUUIDs, model.TaskTypeApprove).
		Where("status IN ? OR claimed_at IS NOT NULL OR source IN ?",
			[]string{model.TaskStatusDone, model.TaskStatusTransferred, model.TaskStatusExpired},
			[]string{model.TaskSourceAddSignBefore, model.TaskSourceAddSignAfter, model.TaskSourceTransfer, model.TaskSourceDelegate}).
		Group("work_uuid").Scan(&processedRows).Error; err != nil {
		return nil, err
	}
	processedByWork := make(map[uuid.UUID]int64, len(processedRows))
	for _, row := range processedRows {
		processedByWork[row.WorkUUID] = row.ProcessedCount
	}
	manageableFlows := make(map[uuid.UUID]bool)
	if includeManagementActions {
		if identity.AuthorityID == 888 {
			for _, flowUUID := range flowUUIDs {
				manageableFlows[flowUUID] = true
			}
		} else {
			var grants []model.FlowGrant
			if err := db.Where("flow_uuid IN ? AND authority_id = ? AND can_manage = ?", flowUUIDs, identity.AuthorityID, true).
				Find(&grants).Error; err != nil {
				return nil, err
			}
			for _, grant := range grants {
				manageableFlows[grant.FlowUUID] = true
			}
		}
	}
	items := make([]model.WorkListItem, 0, len(works))
	for _, work := range works {
		items = append(items, model.WorkListItem{
			Work: work, FlowName: flowNameByUUID[work.FlowUUID],
			AllowedActions: workLevelActions(work, identity.UserID, processedByWork[work.WorkUUID], manageableFlows[work.FlowUUID]),
		})
	}
	return items, nil
}
