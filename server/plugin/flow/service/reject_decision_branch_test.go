package service

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"gorm.io/datatypes"
)

// TestApplyRejectDecisionBranchRollsBackToHistoricalNode 覆盖驳回分支回到历史人工节点：
// 取消当前轮未办结任务、开启新一轮，并恢复目标节点的历史表单快照。
func TestApplyRejectDecisionBranchRollsBackToHistoricalNode(t *testing.T) {
	db := testutil.NewMemoryDB(t,
		&model.FlowTask{}, &model.TransitionExampleStep{}, &model.FlowDelegation{},
	)
	flowUUID := uuid.New()
	workUUID := uuid.New()

	historical := model.TransitionExampleStep{
		FlowUUID: flowUUID, WorkUUID: workUUID, NodeID: "first", NodeTitle: "起草",
		NodeShape: model.EVENT_NODE, Round: 1,
		Status: model.StepStatusDone, Action: model.StepActionApprove, Operator: 1,
		Attr:         datatypes.JSON(`{"amount":5}`),
		SnapshotAttr: datatypes.JSON(`{"amount":5,"note":"原始表单"}`),
	}
	if err := db.Create(&historical).Error; err != nil {
		t.Fatalf("create historical step: %v", err)
	}
	rejected := model.TransitionExampleStep{
		FlowUUID: flowUUID, WorkUUID: workUUID, NodeID: "review", NodeTitle: "复核",
		NodeShape: model.EVENT_NODE, Round: 1,
		Status: model.StepStatusRejected, Action: model.StepActionReject, Operator: 2,
		Attr: datatypes.JSON(`{"amount":9}`),
	}
	if err := db.Create(&rejected).Error; err != nil {
		t.Fatalf("create rejected step: %v", err)
	}
	pending := model.FlowTask{
		TaskKey: "reject-routing-pending", WorkUUID: workUUID, StepID: rejected.ID,
		NodeID: "review", Round: 1, TaskType: model.TaskTypeApprove,
		AssigneeID: 2, Status: model.TaskStatusPending,
	}
	if err := db.Create(&pending).Error; err != nil {
		t.Fatalf("create pending task: %v", err)
	}

	graph := runtimeGraphFixture(
		[]model.Node{
			{ID: "first", Shape: model.EVENT_NODE, Data: model.NodeData{
				AssigneeMode:  "fixed",
				AssigneeScope: datatypes.JSON(`{"type":"user","ids":[1]}`),
			}},
			{ID: "review", Shape: model.EVENT_NODE},
			{ID: "decision", Shape: model.DECISION_NODE},
			{ID: "done", Shape: model.END_SUCCESS_NODE},
		},
		[]runtimeEdge{
			{ID: "e1", SourceID: "review", TargetID: "decision"},
			{ID: "e2", SourceID: "decision", TargetID: "done", Logic: "approve"},
			{ID: "e3", SourceID: "decision", TargetID: "first", Logic: "reject"},
		},
		"first",
	)
	work := model.TransitionExample{
		FlowUUID: flowUUID, WorkUUID: workUUID, Round: 1,
		Status: model.WorkStatusRunning, Starter: 1,
	}

	if err := (&FlowService{}).applyRejectDecisionBranch(
		context.Background(), db, graph, &work, rejected, graph.Nodes["decision"], 2, "材料不全",
	); err != nil {
		t.Fatalf("apply reject decision branch: %v", err)
	}

	if work.Round != 2 {
		t.Fatalf("want round 2 after rollback, got %d", work.Round)
	}
	if work.Status != model.WorkStatusRunning {
		t.Fatalf("want running work, got %s", work.Status)
	}

	var rollbackStep model.TransitionExampleStep
	if err := db.Where("work_uuid = ? AND round = ? AND node_id = ? AND status = ?",
		workUUID, 2, "first", model.StepStatusActive).First(&rollbackStep).Error; err != nil {
		t.Fatalf("load rollback step: %v", err)
	}
	if rollbackStep.Action != model.StepActionRollback {
		t.Fatalf("want rollback action, got %s", rollbackStep.Action)
	}
	if rollbackStep.Comment != "材料不全" {
		t.Fatalf("want rollback comment, got %s", rollbackStep.Comment)
	}
	if got := string(rollbackStep.Attr); !strings.Contains(got, "原始表单") {
		t.Fatalf("rollback step should restore historical snapshot, got %s", got)
	}

	var canceled model.FlowTask
	if err := db.Where("id = ?", pending.ID).First(&canceled).Error; err != nil {
		t.Fatalf("load pending task: %v", err)
	}
	if canceled.Status != model.TaskStatusCanceled {
		t.Fatalf("want pending task canceled, got %s", canceled.Status)
	}

	var newTask model.FlowTask
	if err := db.Where("work_uuid = ? AND round = ? AND node_id = ? AND status = ?",
		workUUID, 2, "first", model.TaskStatusPending).First(&newTask).Error; err != nil {
		t.Fatalf("load rollback task: %v", err)
	}
	if newTask.AssigneeID != 1 {
		t.Fatalf("want rollback task for assignee 1, got %d", newTask.AssigneeID)
	}
}

// TestApplyRejectDecisionBranchEndsWorkOnEndNode 覆盖驳回分支指向结束节点：
// 不改变轮次，按图创建结束步骤，实例最终标记为驳回。
func TestApplyRejectDecisionBranchEndsWorkOnEndNode(t *testing.T) {
	db := testutil.NewMemoryDB(t, &model.TransitionExampleStep{}, &model.TransitionExample{})
	flowUUID := uuid.New()
	workUUID := uuid.New()

	rejected := model.TransitionExampleStep{
		FlowUUID: flowUUID, WorkUUID: workUUID, NodeID: "review", NodeTitle: "复核",
		NodeShape: model.EVENT_NODE, Round: 1,
		Status: model.StepStatusRejected, Action: model.StepActionReject, Operator: 2,
		Attr: datatypes.JSON(`{"amount":9}`),
	}
	if err := db.Create(&rejected).Error; err != nil {
		t.Fatalf("create rejected step: %v", err)
	}

	graph := runtimeGraphFixture(
		[]model.Node{
			{ID: "review", Shape: model.EVENT_NODE},
			{ID: "decision", Shape: model.DECISION_NODE},
			{ID: "approved", Shape: model.END_SUCCESS_NODE},
			{ID: "rejected", Shape: model.END_FAIL_NODE},
		},
		[]runtimeEdge{
			{ID: "e1", SourceID: "review", TargetID: "decision"},
			{ID: "e2", SourceID: "decision", TargetID: "approved", Logic: "approve"},
			{ID: "e3", SourceID: "decision", TargetID: "rejected", Logic: "reject"},
		},
		"review",
	)
	work := model.TransitionExample{
		FlowUUID: flowUUID, WorkUUID: workUUID, Round: 1,
		Status: model.WorkStatusRunning, Starter: 2, Version: 1,
		SerialNo: "TEST-" + workUUID.String()[:8],
	}
	if err := db.Create(&work).Error; err != nil {
		t.Fatalf("create work: %v", err)
	}

	if err := (&FlowService{}).applyRejectDecisionBranch(
		context.Background(), db, graph, &work, rejected, graph.Nodes["decision"], 2, "不同意",
	); err != nil {
		t.Fatalf("apply reject decision branch: %v", err)
	}
	if work.Round != 1 {
		t.Fatalf("end-node reject should keep round 1, got %d", work.Round)
	}

	var endStep model.TransitionExampleStep
	if err := db.Where("work_uuid = ? AND node_id = ?", workUUID, "rejected").First(&endStep).Error; err != nil {
		t.Fatalf("load end step: %v", err)
	}
	if err := (&FlowService{}).refreshWorkState(db, &work); err != nil {
		t.Fatalf("refresh work state: %v", err)
	}
	if work.Status != model.WorkStatusRejected {
		t.Fatalf("want rejected work, got %s", work.Status)
	}
}
