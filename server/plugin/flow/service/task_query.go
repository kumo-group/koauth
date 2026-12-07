package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

const (
	taskListTodo = "todo"
	taskListDone = "done"
	taskListCC   = "cc"
)

func (s *TaskService) GetMyTodoList(ctx context.Context, info model.TaskSearch) ([]model.TaskListItem, int64, error) {
	return s.getMyTaskList(ctx, info, taskListTodo)
}

func (s *TaskService) GetMyDoneList(ctx context.Context, info model.TaskSearch) ([]model.TaskListItem, int64, error) {
	return s.getMyTaskList(ctx, info, taskListDone)
}

func (s *TaskService) GetMyCCList(ctx context.Context, info model.TaskSearch) ([]model.TaskListItem, int64, error) {
	return s.getMyTaskList(ctx, info, taskListCC)
}

func (s *TaskService) GetMyStartedList(ctx context.Context, info model.TaskSearch) ([]model.WorkListItem, int64, error) {
	identity, err := taskQueryIdentity(ctx)
	if err != nil {
		return nil, 0, err
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).Model(new(model.TransitionExample)).
		Where("starter = ?", identity.UserID)
	if flowUUID := strings.TrimSpace(info.FlowUUID); flowUUID != "" {
		db = db.Where("flow_uuid = ?", flowUUID)
	}
	if keyword := strings.TrimSpace(info.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("title LIKE ? OR serial_no LIKE ?", like, like)
	}
	if urgency := strings.TrimSpace(info.Urgency); urgency != "" {
		db = db.Where("urgency = ?", urgency)
	}
	if status := strings.TrimSpace(info.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	if info.StartAt != nil {
		db = db.Where("created_at >= ?", info.StartAt)
	}
	if info.EndAt != nil {
		db = db.Where("created_at < ?", info.EndAt)
	}
	var total int64
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	limit, offset := info.LimitOffset()
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	var works []model.TransitionExample
	if err = db.Order("id desc").Find(&works).Error; err != nil {
		return nil, 0, err
	}
	items, err := hydrateWorkListItems(ctx, works, false)
	return items, total, err
}

func (s *TaskService) GetMyCount(ctx context.Context) (model.TaskCounts, error) {
	identity, err := taskQueryIdentity(ctx)
	if err != nil {
		return model.TaskCounts{}, err
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	counts := model.TaskCounts{}
	if err = myTaskBaseQuery(db, identity.UserID).
		Where("task.task_type = ? AND task.status = ?", model.TaskTypeApprove, model.TaskStatusPending).
		Where(afterAddSignVisibleSQL, model.TaskSourceAddSignAfter, model.TaskStatusDone, model.StepActionApprove).
		Where(beforeAddSignUnblockedSQL, model.TaskSourceAddSignBefore, model.TaskStatusPending).
		Count(&counts.Todo).Error; err != nil {
		return counts, err
	}
	if err = myTaskBaseQuery(db, identity.UserID).
		Where("task.task_type = ? AND task.status IN ? AND task.action <> ''", model.TaskTypeApprove,
			[]string{model.TaskStatusDone, model.TaskStatusTransferred}).
		Count(&counts.Done).Error; err != nil {
		return counts, err
	}
	if err = myTaskBaseQuery(db, identity.UserID).
		Where("task.task_type = ? AND task.status = ?", model.TaskTypeCC, model.TaskStatusPending).
		Count(&counts.CCUnread).Error; err != nil {
		return counts, err
	}
	if err = db.Model(new(model.TransitionExample)).
		Where("starter = ? AND status = ?", identity.UserID, model.WorkStatusRunning).
		Count(&counts.Started).Error; err != nil {
		return counts, err
	}
	return counts, nil
}

func (s *TaskService) getMyTaskList(ctx context.Context, info model.TaskSearch, kind string) ([]model.TaskListItem, int64, error) {
	identity, err := taskQueryIdentity(ctx)
	if err != nil {
		return nil, 0, err
	}
	db := myTaskBaseQuery(global.KMA_DB.WithContext(datascope.WithSystem(ctx)), identity.UserID)
	switch kind {
	case taskListTodo:
		db = db.Where("task.task_type = ? AND task.status = ?", model.TaskTypeApprove, model.TaskStatusPending).
			Where(afterAddSignVisibleSQL, model.TaskSourceAddSignAfter, model.TaskStatusDone, model.StepActionApprove).
			Where(beforeAddSignUnblockedSQL, model.TaskSourceAddSignBefore, model.TaskStatusPending)
	case taskListDone:
		db = db.Where("task.task_type = ? AND task.status IN ? AND task.action <> ''", model.TaskTypeApprove,
			[]string{model.TaskStatusDone, model.TaskStatusTransferred})
	case taskListCC:
		db = db.Where("task.task_type = ?", model.TaskTypeCC)
		if status := strings.TrimSpace(info.Status); status != "" {
			db = db.Where("task.status = ?", status)
		} else {
			db = db.Where("task.status IN ?", []string{model.TaskStatusPending, model.TaskStatusDone})
		}
	default:
		return nil, 0, errors.New("未知任务列表类型")
	}
	if flowUUID := strings.TrimSpace(info.FlowUUID); flowUUID != "" {
		db = db.Where("work.flow_uuid = ?", flowUUID)
	}
	if info.StarterID > 0 {
		db = db.Where("work.starter = ?", info.StarterID)
	}
	if urgency := strings.TrimSpace(info.Urgency); urgency != "" {
		db = db.Where("work.urgency = ?", urgency)
	}
	if keyword := strings.TrimSpace(info.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("work.title LIKE ? OR work.serial_no LIKE ?", like, like)
	}
	if info.OnlyOverdue {
		db = db.Where("task.due_at IS NOT NULL AND task.due_at < ?", time.Now().UTC())
	}
	if info.StartAt != nil {
		db = db.Where("work.created_at >= ?", info.StartAt)
	}
	if info.EndAt != nil {
		db = db.Where("work.created_at < ?", info.EndAt)
	}
	var total int64
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	limit, offset := info.LimitOffset()
	if limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	var tasks []model.FlowTask
	if err = db.Select("task.*").Order("task.id desc").Find(&tasks).Error; err != nil {
		return nil, 0, err
	}
	items, err := hydrateTaskListItems(ctx, tasks)
	return items, total, err
}

const afterAddSignVisibleSQL = `(task.source <> ? OR EXISTS (
	SELECT 1 FROM kma_flow_task AS parent
	WHERE parent.id = task.source_task_id
		AND parent.status = ?
		AND parent.action = ?
		AND parent.deleted_at IS NULL
))`

const beforeAddSignUnblockedSQL = `NOT EXISTS (
	SELECT 1 FROM kma_flow_task AS before_child
	WHERE before_child.source_task_id = task.id
		AND before_child.source = ?
		AND before_child.status = ?
		AND before_child.deleted_at IS NULL
)`

func myTaskBaseQuery(db *gorm.DB, userID uint) *gorm.DB {
	return db.Table("kma_flow_task AS task").
		Joins("JOIN kma_flow_transition_example AS work ON work.work_uuid = task.work_uuid AND work.deleted_at IS NULL").
		Where("task.deleted_at IS NULL AND task.assignee_id = ?", userID)
}

func taskQueryIdentity(ctx context.Context) (*datascope.Identity, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity.IsSystem || identity.UserID == 0 {
		return nil, errors.New("任务查询需要登录用户身份")
	}
	return identity, nil
}

func hydrateTaskListItems(ctx context.Context, tasks []model.FlowTask) ([]model.TaskListItem, error) {
	if len(tasks) == 0 {
		return []model.TaskListItem{}, nil
	}
	workUUIDs := make([]uuid.UUID, 0, len(tasks))
	stepIDs := make([]uint, 0, len(tasks))
	for _, task := range tasks {
		workUUIDs = append(workUUIDs, task.WorkUUID)
		stepIDs = append(stepIDs, task.StepID)
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	var works []model.TransitionExample
	if err := db.Where("work_uuid IN ?", workUUIDs).Find(&works).Error; err != nil {
		return nil, err
	}
	var steps []model.TransitionExampleStep
	if err := db.Where("id IN ?", stepIDs).Find(&steps).Error; err != nil {
		return nil, err
	}
	workByUUID := make(map[uuid.UUID]model.TransitionExample, len(works))
	flowUUIDs := make([]uuid.UUID, 0, len(works))
	for _, work := range works {
		workByUUID[work.WorkUUID] = work
		flowUUIDs = append(flowUUIDs, work.FlowUUID)
	}
	stepByID := make(map[uint]model.TransitionExampleStep, len(steps))
	for _, step := range steps {
		stepByID[step.ID] = step
	}
	var flows []model.Flow
	if len(flowUUIDs) > 0 {
		if err := db.Where("uuid IN ?", flowUUIDs).Find(&flows).Error; err != nil {
			return nil, err
		}
	}
	flowNameByUUID := make(map[uuid.UUID]string, len(flows))
	for _, flow := range flows {
		flowNameByUUID[flow.UUID] = flow.Name
	}
	items := make([]model.TaskListItem, 0, len(tasks))
	for _, task := range tasks {
		work := workByUUID[task.WorkUUID]
		nodeTitle := task.NodeID
		step := stepByID[task.StepID]
		if strings.TrimSpace(step.NodeTitle) != "" {
			nodeTitle = step.NodeTitle
		}
		actions, err := allowedTaskActions(db, work, step, task)
		if err != nil {
			return nil, err
		}
		items = append(items, model.TaskListItem{
			Task: task, Work: work, FlowName: flowNameByUUID[work.FlowUUID], NodeTitle: nodeTitle, AllowedActions: actions,
		})
	}
	return items, nil
}
