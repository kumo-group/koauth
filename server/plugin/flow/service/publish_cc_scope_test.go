package service

import (
	"context"
	"strings"
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	system "github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"gorm.io/datatypes"
)

func TestValidatePublishNodeConfigurationAllowsEmptyUserCCScope(t *testing.T) {
	db := testutil.NewMemoryDB(t, &system.SysUser{})

	err := (&FlowService{}).validatePublishNodeConfigurationTx(
		context.Background(), db, publishValidationGraph(`{"type":"user","ids":[]}`),
	)
	if err != nil {
		t.Fatalf("empty user cc scope should not block publish, got %v", err)
	}
}

func TestValidatePublishNodeConfigurationRejectsUserCCWithoutEnabledUsers(t *testing.T) {
	db := testutil.NewMemoryDB(t, &system.SysUser{})

	err := (&FlowService{}).validatePublishNodeConfigurationTx(
		context.Background(), db, publishValidationGraph(`{"type":"user","ids":[999]}`),
	)
	if err == nil || !strings.Contains(err.Error(), "抄送人不可解析") {
		t.Fatalf("configured cc scope without valid users should still fail, got %v", err)
	}
}

func TestCcScopeConfigured(t *testing.T) {
	tests := []struct {
		name  string
		scope *model.AssigneeScope
		want  bool
	}{
		{name: "nil", scope: nil, want: false},
		{name: "empty user", scope: &model.AssigneeScope{Type: "user"}, want: false},
		{name: "user with ids", scope: &model.AssigneeScope{Type: "user", IDs: []uint{1}}, want: true},
		{name: "initiator", scope: &model.AssigneeScope{Type: "initiator"}, want: true},
		{name: "starter dept", scope: &model.AssigneeScope{Type: "starterDept"}, want: true},
		{name: "role without ids", scope: &model.AssigneeScope{Type: "role"}, want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ccScopeConfigured(test.scope); got != test.want {
				t.Fatalf("ccScopeConfigured(%+v) = %v, want %v", test.scope, got, test.want)
			}
		})
	}
}

func publishValidationGraph(ccScope string) model.Graph {
	return model.Graph{
		Nodes: []model.Node{
			{
				ID:    "node.review",
				Shape: model.EVENT_NODE,
				Data: model.NodeData{
					Title:         "审核",
					AssigneeMode:  "initiator",
					AssigneeScope: datatypes.JSON(`{"type":"initiator"}`),
					CCScope:       datatypes.JSON(ccScope),
					SignMode:      "any",
					RejectMode:    "any",
					RejectPolicy:  "to_prev",
				},
			},
		},
	}
}
