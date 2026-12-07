package service

import (
	"strings"
	"testing"

	"github.com/kumo-group/koauth/plugin/flow/model"
)

func TestApproveRoutingLogic(t *testing.T) {
	cases := []struct {
		name   string
		graph  *runtimeGraph
		nodeID string
		want   string
	}{
		{
			name: "decision node with approve branch",
			graph: runtimeGraphFixture(
				[]model.Node{
					{ID: "approval", Shape: model.EVENT_NODE},
					{ID: "decision", Shape: model.DECISION_NODE},
				},
				[]runtimeEdge{
					{ID: "e1", SourceID: "approval", TargetID: "decision"},
					{ID: "e2", SourceID: "decision", TargetID: "done", Logic: "approve"},
					{ID: "e3", SourceID: "decision", TargetID: "rejected", Logic: "REJECT"},
				},
				"start",
			),
			nodeID: "approval",
			want:   model.StepActionApprove,
		},
		{
			name: "decision node keeps default branch only",
			graph: runtimeGraphFixture(
				[]model.Node{
					{ID: "approval", Shape: model.EVENT_NODE},
					{ID: "decision", Shape: model.DECISION_NODE},
				},
				[]runtimeEdge{
					{ID: "e1", SourceID: "approval", TargetID: "decision"},
					{ID: "e2", SourceID: "decision", TargetID: "done", Logic: ""},
					{ID: "e3", SourceID: "decision", TargetID: "rejected", Logic: "reject"},
				},
				"start",
			),
			nodeID: "approval",
			want:   "",
		},
		{
			name: "successor is not a decision node",
			graph: runtimeGraphFixture(
				[]model.Node{
					{ID: "approval", Shape: model.EVENT_NODE},
					{ID: "next", Shape: model.EVENT_NODE},
				},
				[]runtimeEdge{
					{ID: "e1", SourceID: "approval", TargetID: "next"},
				},
				"start",
			),
			nodeID: "approval",
			want:   "",
		},
		{
			name: "node has multiple successors",
			graph: runtimeGraphFixture(
				[]model.Node{
					{ID: "approval", Shape: model.EVENT_NODE},
					{ID: "decision", Shape: model.DECISION_NODE},
					{ID: "other", Shape: model.EVENT_NODE},
				},
				[]runtimeEdge{
					{ID: "e1", SourceID: "approval", TargetID: "decision"},
					{ID: "e2", SourceID: "approval", TargetID: "other"},
					{ID: "e3", SourceID: "decision", TargetID: "done", Logic: "approve"},
				},
				"start",
			),
			nodeID: "approval",
			want:   "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := (&FlowService{}).approveRoutingLogic(tc.graph, tc.nodeID)
			if got != tc.want {
				t.Fatalf("want routing logic %q, got %q", tc.want, got)
			}
		})
	}
}

func TestRejectDecisionNode(t *testing.T) {
	cases := []struct {
		name  string
		graph *runtimeGraph
		want  bool
	}{
		{
			name: "decision node owns reject branch",
			graph: runtimeGraphFixture(
				[]model.Node{
					{ID: "approval", Shape: model.EVENT_NODE},
					{ID: "decision", Shape: model.DECISION_NODE},
				},
				[]runtimeEdge{
					{ID: "e1", SourceID: "approval", TargetID: "decision"},
					{ID: "e2", SourceID: "decision", TargetID: "done", Logic: ""},
					{ID: "e3", SourceID: "decision", TargetID: "rejected", Logic: "reject"},
				},
				"start",
			),
			want: true,
		},
		{
			name: "decision node has no reject branch",
			graph: runtimeGraphFixture(
				[]model.Node{
					{ID: "approval", Shape: model.EVENT_NODE},
					{ID: "decision", Shape: model.DECISION_NODE},
				},
				[]runtimeEdge{
					{ID: "e1", SourceID: "approval", TargetID: "decision"},
					{ID: "e2", SourceID: "decision", TargetID: "high", Expression: "previous.amount >= 1000"},
					{ID: "e3", SourceID: "decision", TargetID: "low", Expression: "previous.amount < 1000"},
				},
				"start",
			),
			want: false,
		},
		{
			name: "successor is not a decision node",
			graph: runtimeGraphFixture(
				[]model.Node{
					{ID: "approval", Shape: model.EVENT_NODE},
					{ID: "next", Shape: model.EVENT_NODE},
				},
				[]runtimeEdge{
					{ID: "e1", SourceID: "approval", TargetID: "next"},
				},
				"start",
			),
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node, got := (&FlowService{}).rejectDecisionNode(tc.graph, "approval")
			if got != tc.want {
				t.Fatalf("want routes through decision %v, got %v", tc.want, got)
			}
			if tc.want && node.ID != "decision" {
				t.Fatalf("want decision node, got %s", node.ID)
			}
		})
	}
}

func TestFindDecisionEdgeByLogic(t *testing.T) {
	edges := []runtimeEdge{
		{ID: "pass", Logic: ""},
		{ID: "reject", Logic: " Reject "},
	}
	edge, exists := findDecisionEdgeByLogic(edges, model.StepActionReject)
	if !exists || edge.ID != "reject" {
		t.Fatalf("want reject edge, got %+v (exists=%v)", edge, exists)
	}
	if _, exists = findDecisionEdgeByLogic(edges, "approve"); exists {
		t.Fatal("approve edge should not be found")
	}
}

func TestValidateApprovalDecisionRouting(t *testing.T) {
	baseNodes := []model.Node{
		{ID: "approval", Shape: model.EVENT_NODE},
		{ID: "decision", Shape: model.DECISION_NODE},
		{ID: "done", Shape: model.END_SUCCESS_NODE},
		{ID: "rejected", Shape: model.END_FAIL_NODE},
		{ID: "previous", Shape: model.EVENT_NODE},
		{ID: "script", Shape: model.SCRIPT_NODE},
	}

	cases := []struct {
		name    string
		edges   []model.Edge
		wantErr string
	}{
		{
			name: "approve and reject branches",
			edges: []model.Edge{
				graphEdge("e1", "approval", "decision", "", ""),
				graphEdge("e2", "decision", "done", "approve", ""),
				graphEdge("e3", "decision", "rejected", "reject", ""),
			},
		},
		{
			name: "default pass branch with reject branch",
			edges: []model.Edge{
				graphEdge("e1", "approval", "decision", "", ""),
				graphEdge("e2", "decision", "done", "", ""),
				graphEdge("e3", "decision", "previous", "reject", ""),
			},
		},
		{
			name: "reject branch missing",
			edges: []model.Edge{
				graphEdge("e1", "approval", "decision", "", ""),
				graphEdge("e2", "decision", "done", "approve", ""),
			},
			wantErr: "缺少驳回分支",
		},
		{
			name: "pass branch missing",
			edges: []model.Edge{
				graphEdge("e1", "approval", "decision", "", ""),
				graphEdge("e2", "decision", "high", "other", ""),
				graphEdge("e3", "decision", "rejected", "reject", ""),
			},
			wantErr: "缺少通过分支",
		},
		{
			name: "reject branch targets unsupported node",
			edges: []model.Edge{
				graphEdge("e1", "approval", "decision", "", ""),
				graphEdge("e2", "decision", "done", "approve", ""),
				graphEdge("e3", "decision", "script", "reject", ""),
			},
			wantErr: "只能指向人工节点或结束节点",
		},
		{
			name: "reject branch targets the approval node itself",
			edges: []model.Edge{
				graphEdge("e1", "approval", "decision", "", ""),
				graphEdge("e2", "decision", "done", "approve", ""),
				graphEdge("e3", "decision", "approval", "reject", ""),
			},
			wantErr: "不能指回当前节点",
		},
		{
			name: "plain expression decision is not an approval result router",
			edges: []model.Edge{
				graphEdge("e1", "approval", "decision", "", ""),
				graphEdge("e2", "decision", "high", "", "previous.amount >= 1000"),
				graphEdge("e3", "decision", "low", "", "previous.amount < 1000"),
			},
		},
		{
			name: "multiple successors are left to graph validation",
			edges: []model.Edge{
				graphEdge("e1", "approval", "decision", "", ""),
				graphEdge("e4", "approval", "previous", "", ""),
				graphEdge("e2", "decision", "done", "approve", ""),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			graph := model.Graph{Nodes: baseNodes, Edges: tc.edges}
			err := validateApprovalDecisionRouting(graph, baseNodes[0])
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("want no error, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("want error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func runtimeGraphFixture(nodes []model.Node, edges []runtimeEdge, startID string) *runtimeGraph {
	graph := &runtimeGraph{
		Nodes:       make(map[string]model.Node, len(nodes)),
		Outgoing:    make(map[string][]runtimeEdge, len(nodes)),
		StartNodeID: startID,
	}
	for _, node := range nodes {
		graph.Nodes[node.ID] = node
	}
	for _, edge := range edges {
		graph.Outgoing[edge.SourceID] = append(graph.Outgoing[edge.SourceID], edge)
	}
	return graph
}

func graphEdge(id, source, target, logic, expression string) model.Edge {
	return model.Edge{
		ID:     id,
		Shape:  "edge",
		Data:   model.EdgeData{Logic: logic, Expression: expression},
		Source: &model.Source{EdgeEndpoint: model.EdgeEndpoint{Cell: source}},
		Target: &model.Target{EdgeEndpoint: model.EdgeEndpoint{Cell: target}},
	}
}
