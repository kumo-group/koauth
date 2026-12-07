package service

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/internal/testutil"
	custommodel "github.com/kumo-group/koauth/plugin/customform/model"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/datatypes"
)

// TestPublishValidationAndStartFormResolveCustomForm 覆盖两个回归点：
//  1. 节点只配置了自定义表单、抄送来源为设计器默认空值 {type:"user",ids:[]} 时，
//     节点配置校验与表单引用校验都应通过；
//  2. 发布后发起目录应返回该自定义表单的运行时 Schema。
func TestPublishValidationAndStartFormResolveCustomForm(t *testing.T) {
	db := testutil.NewMemoryDB(t,
		&model.Flow{}, &model.FlowVersion{},
		&custommodel.Definition{}, &custommodel.Version{},
	)

	formID, versionID := createPublishedCustomForm(t)
	flowUUID := uuid.New()
	formRef := fmt.Sprintf(
		`{"source":"customform","formID":%d,"versionID":%d,"version":1}`, formID, versionID,
	)
	graph := model.Graph{
		FlowUUID: flowUUID.String(),
		Nodes: []model.Node{
			{ID: "flow.start", Shape: model.START_NODE, Data: model.NodeData{Title: "开始"}},
			{
				ID:    "flow.submit",
				Shape: model.EVENT_NODE,
				Data: model.NodeData{
					Title:         "提交申请",
					AssigneeMode:  "initiator",
					AssigneeScope: datatypes.JSON(`{"type":"initiator"}`),
					CCScope:       datatypes.JSON(`{"type":"user","ids":[]}`),
					FormRef:       datatypes.JSON(formRef),
					SignMode:      "any",
					RejectMode:    "any",
					RejectPolicy:  "to_prev",
				},
			},
			{ID: "flow.end", Shape: model.END_SUCCESS_NODE, Data: model.NodeData{Title: "完成"}},
		},
		Edges: []model.Edge{
			{
				ID:     "flow.edge.1",
				Source: &model.Source{EdgeEndpoint: model.EdgeEndpoint{Cell: "flow.start"}},
				Target: &model.Target{EdgeEndpoint: model.EdgeEndpoint{Cell: "flow.submit"}},
			},
			{
				ID:     "flow.edge.2",
				Source: &model.Source{EdgeEndpoint: model.EdgeEndpoint{Cell: "flow.submit"}},
				Target: &model.Target{EdgeEndpoint: model.EdgeEndpoint{Cell: "flow.end"}},
			},
		},
	}

	ctx := context.Background()
	flowService := &FlowService{}
	if err := flowService.validatePublishNodeConfigurationTx(ctx, db, graph); err != nil {
		t.Fatalf("empty cc scope should not block publish: %v", err)
	}
	if err := flowService.validateFormReferences(ctx, graph); err != nil {
		t.Fatalf("custom form reference should be valid: %v", err)
	}

	snapshot, checksum, err := snapshotGraph(graph)
	if err != nil {
		t.Fatalf("snapshot graph: %v", err)
	}
	now := time.Now()
	version := model.FlowVersion{
		FlowUUID: flowUUID, VersionNumber: 1, Status: model.VersionStatusPublished,
		GraphSnapshot: snapshot, Checksum: checksum, PublishedAt: &now,
	}
	if err = db.Create(&version).Error; err != nil {
		t.Fatalf("create published version: %v", err)
	}
	flow := model.Flow{
		Name: "自定义表单流程", Code: "flow.custom.form.test", UUID: flowUUID,
		Enabled: true, CurrentVersionID: version.ID, DraftVersionID: version.ID,
	}
	if err = db.Create(&flow).Error; err != nil {
		t.Fatalf("create flow: %v", err)
	}

	startableCtx := datascope.WithIdentity(ctx, &datascope.Identity{
		UserID: 1, AuthorityID: 888, Scope: datascope.ScopeAll,
	})
	list, err := (&WorkService{}).GetStartableList(startableCtx)
	if err != nil {
		t.Fatalf("get startable list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("want 1 startable flow, got %d", len(list))
	}
	startForm := list[0].StartForm
	if startForm.Source != customFormSource {
		t.Fatalf("want custom form start form, got %+v", startForm)
	}
	if startForm.FormID != formID || startForm.VersionID != versionID || startForm.Version != 1 {
		t.Fatalf("unexpected custom form reference: %+v", startForm)
	}
	if !strings.Contains(string(startForm.Schema), `"subject"`) {
		t.Fatalf("start form schema should contain custom fields, got %s", startForm.Schema)
	}
}

// TestStartFormResolvesFirstManualNodeForNonInitiatorMode 覆盖“发起时指定/固定办理人”的首个人工节点：
// 发起页的“申请信息”仍应使用该节点表单，但发起时不应自动提交该节点（仍需由办理人处理）。
func TestStartFormResolvesFirstManualNodeForNonInitiatorMode(t *testing.T) {
	for _, mode := range []string{"start", "fixed"} {
		t.Run(mode, func(t *testing.T) {
			testutil.NewMemoryDB(t,
				&model.Flow{}, &model.FlowVersion{},
				&custommodel.Definition{}, &custommodel.Version{},
			)
			formID, versionID := createPublishedCustomForm(t)
			flowUUID := uuid.New()
			formRef := fmt.Sprintf(
				`{"source":"customform","formID":%d,"versionID":%d,"version":1}`, formID, versionID,
			)
			graph := model.Graph{
				FlowUUID: flowUUID.String(),
				Nodes: []model.Node{
					{ID: "flow.start", Shape: model.START_NODE, Data: model.NodeData{Title: "开始"}},
					{
						ID:    "flow.first",
						Shape: model.EVENT_NODE,
						Data: model.NodeData{
							Title:         "业务节点",
							AssigneeMode:  mode,
							AssigneeScope: datatypes.JSON(`{"type":"user","ids":[2]}`),
							FormRef:       datatypes.JSON(formRef),
							SignMode:      "any",
							RejectMode:    "any",
							RejectPolicy:  "to_prev",
						},
					},
					{ID: "flow.end", Shape: model.END_SUCCESS_NODE, Data: model.NodeData{Title: "完成"}},
				},
				Edges: []model.Edge{
					{
						ID:     "flow.edge.1",
						Source: &model.Source{EdgeEndpoint: model.EdgeEndpoint{Cell: "flow.start"}},
						Target: &model.Target{EdgeEndpoint: model.EdgeEndpoint{Cell: "flow.first"}},
					},
					{
						ID:     "flow.edge.2",
						Source: &model.Source{EdgeEndpoint: model.EdgeEndpoint{Cell: "flow.first"}},
						Target: &model.Target{EdgeEndpoint: model.EdgeEndpoint{Cell: "flow.end"}},
					},
				},
			}

			runtimeGraph, err := (&FlowService{}).buildRuntimeGraph(graph)
			if err != nil {
				t.Fatalf("build runtime graph: %v", err)
			}
			if _, autoSubmit := directInitiatorSubmissionNode(runtimeGraph); autoSubmit {
				t.Fatalf("mode %q should not auto-submit the first node", mode)
			}
			formNode, exists := startFormNode(runtimeGraph)
			if !exists || formNode.ID != "flow.first" {
				t.Fatalf("want flow.first as start form node, got %+v (exists=%v)", formNode, exists)
			}

			snapshot, checksum, err := snapshotGraph(graph)
			if err != nil {
				t.Fatalf("snapshot graph: %v", err)
			}
			now := time.Now()
			version := model.FlowVersion{
				FlowUUID: flowUUID, VersionNumber: 1, Status: model.VersionStatusPublished,
				GraphSnapshot: snapshot, Checksum: checksum, PublishedAt: &now,
			}
			if err = global.KMA_DB.Create(&version).Error; err != nil {
				t.Fatalf("create published version: %v", err)
			}
			flow := model.Flow{
				Name: "非发起人办理首节点流程", Code: "flow.first.node." + mode, UUID: flowUUID,
				Enabled: true, CurrentVersionID: version.ID, DraftVersionID: version.ID,
			}
			if err = global.KMA_DB.Create(&flow).Error; err != nil {
				t.Fatalf("create flow: %v", err)
			}

			startableCtx := datascope.WithIdentity(context.Background(), &datascope.Identity{
				UserID: 1, AuthorityID: 888, Scope: datascope.ScopeAll,
			})
			list, err := (&WorkService{}).GetStartableList(startableCtx)
			if err != nil {
				t.Fatalf("get startable list: %v", err)
			}
			if len(list) != 1 {
				t.Fatalf("want 1 startable flow, got %d", len(list))
			}
			startForm := list[0].StartForm
			if startForm.Source != customFormSource {
				t.Fatalf("want custom form start form, got %+v", startForm)
			}
			if !strings.Contains(string(startForm.Schema), `"subject"`) {
				t.Fatalf("start form schema should contain custom fields, got %s", startForm.Schema)
			}
		})
	}
}

// TestStartFormNodeRequiresUniqueManualSuccessor 保证发起表单只来自开始节点的唯一后继人工节点。
func TestStartFormNodeRequiresUniqueManualSuccessor(t *testing.T) {
	eventNode := func(id string) model.Node {
		return model.Node{ID: id, Shape: model.EVENT_NODE}
	}
	cases := []struct {
		name     string
		nodes    map[string]model.Node
		outgoing map[string][]runtimeEdge
		wantID   string
	}{
		{
			name: "unique event successor",
			nodes: map[string]model.Node{
				"start": {ID: "start", Shape: model.START_NODE},
				"first": eventNode("first"),
			},
			outgoing: map[string][]runtimeEdge{
				"start": {{ID: "e1", SourceID: "start", TargetID: "first"}},
			},
			wantID: "first",
		},
		{
			name: "two successors",
			nodes: map[string]model.Node{
				"start":  {ID: "start", Shape: model.START_NODE},
				"first":  eventNode("first"),
				"second": eventNode("second"),
			},
			outgoing: map[string][]runtimeEdge{
				"start": {
					{ID: "e1", SourceID: "start", TargetID: "first"},
					{ID: "e2", SourceID: "start", TargetID: "second"},
				},
			},
		},
		{
			name: "non manual successor",
			nodes: map[string]model.Node{
				"start":    {ID: "start", Shape: model.START_NODE},
				"decision": {ID: "decision", Shape: model.DECISION_NODE},
			},
			outgoing: map[string][]runtimeEdge{
				"start": {{ID: "e1", SourceID: "start", TargetID: "decision"}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			graph := &runtimeGraph{Nodes: tc.nodes, Outgoing: tc.outgoing, StartNodeID: "start"}
			node, exists := startFormNode(graph)
			if tc.wantID == "" {
				if exists {
					t.Fatalf("want no start form node, got %s", node.ID)
				}
				return
			}
			if !exists || node.ID != tc.wantID {
				t.Fatalf("want %s, got %s (exists=%v)", tc.wantID, node.ID, exists)
			}
		})
	}
}

func createPublishedCustomForm(t *testing.T) (uint, uint) {
	t.Helper()
	now := time.Now()
	definition := custommodel.Definition{
		Name: "采购申请自定义表单", Code: "flow_custom_form_test",
		Status:      custommodel.StatusPublished,
		DraftSchema: datatypes.JSON(`[]`), DraftOptions: datatypes.JSON(`{}`),
		Revision: 1,
	}
	if err := global.KMA_DB.Create(&definition).Error; err != nil {
		t.Fatalf("create custom form definition: %v", err)
	}
	version := custommodel.Version{
		FormID: definition.ID, Version: 1, SourceRevision: 1,
		Schema:      datatypes.JSON(`[{"type":"input","field":"subject","title":"申请标题"}]`),
		Options:     datatypes.JSON(`{}`),
		Checksum:    "test-checksum",
		PublishedAt: now,
	}
	if err := global.KMA_DB.Create(&version).Error; err != nil {
		t.Fatalf("create custom form version: %v", err)
	}
	if err := global.KMA_DB.Model(&custommodel.Definition{}).Where("id = ?", definition.ID).
		Updates(map[string]any{"current_version_id": version.ID, "current_version_number": 1}).Error; err != nil {
		t.Fatalf("publish custom form definition: %v", err)
	}
	return definition.ID, version.ID
}
