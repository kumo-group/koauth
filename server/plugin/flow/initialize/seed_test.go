package initialize

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/internal/testutil"
	system "github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/plugin/flow/service"
	"github.com/kumo-group/koauth/utils/datascope"
)

func TestSeedDefaultFlowsCreatesFivePublishedAuthorizedDefinitions(t *testing.T) {
	newFlowSeedDB(t)
	ctx := context.Background()
	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatalf("播种默认流程失败: %v", err)
	}

	var flows []model.Flow
	if err := global.KMA_DB.Order("code ASC").Find(&flows).Error; err != nil {
		t.Fatal(err)
	}
	if len(flows) != 5 {
		t.Fatalf("应播种 5 套流程，实际 %d", len(flows))
	}
	for _, flow := range flows {
		if !flow.Enabled || flow.CurrentVersionID == 0 || flow.DraftVersionID == 0 {
			t.Errorf("默认流程未发布启用或缺少草稿: %+v", flow)
		}
		var published model.FlowVersion
		if err := global.KMA_DB.Where("id = ? AND flow_uuid = ?", flow.CurrentVersionID, flow.UUID).Find(&published).Error; err != nil {
			t.Fatal(err)
		}
		if published.ID == 0 || published.Status != model.VersionStatusPublished || len(published.GraphSnapshot) == 0 {
			t.Errorf("默认流程发布版本不正确: %+v", published)
		}
		var publishedGraph model.Graph
		if err := json.Unmarshal(published.GraphSnapshot, &publishedGraph); err != nil {
			t.Fatal(err)
		}
		assertDefaultStageAssigneesStart(t, publishedGraph)
		assertDefaultGraphRejectReturnDesign(t, publishedGraph)
		assertDefaultGraphRejectDecisions(t, publishedGraph)
		assertDefaultGraphDecisionSpacing(t, publishedGraph)
		assertDefaultGraphSingleRow(t, publishedGraph)
		assertPremiumDefaultGraph(t, flow.Code, publishedGraph)
		assertDefaultGraphParallelSigning(t, flow.Code, publishedGraph)
		var grant model.FlowGrant
		if err := global.KMA_DB.Where("flow_uuid = ? AND authority_id = ?", flow.UUID, 888).Find(&grant).Error; err != nil {
			t.Fatal(err)
		}
		if grant.ID == 0 || !grant.CanStart || !grant.CanView || !grant.CanEdit || !grant.CanManage {
			t.Errorf("默认流程角色 888 授权不完整: %+v", grant)
		}
	}
}

func TestSeedDefaultFlowsMigratesLegacyDefaultAssigneesAndPublishesOnce(t *testing.T) {
	newFlowSeedDB(t)
	ctx := datascope.WithSystem(context.Background())
	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}

	var flow model.Flow
	if err := global.KMA_DB.Where("code = ?", "builtin.leave").Find(&flow).Error; err != nil {
		t.Fatal(err)
	}
	graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
	if err != nil {
		t.Fatal(err)
	}
	for index := range graph.Nodes {
		if !strings.Contains(graph.Nodes[index].ID, ".stage.") {
			continue
		}
		graph.Nodes[index].Data.AssigneeMode = "fixed"
		graph.Nodes[index].Data.AssigneeScope = jsonData(model.AssigneeScope{Type: "role", IDs: []uint{888}})
		graph.Nodes[index].Data.Description = "运营自定义审批说明"
	}
	resetGraphPersistenceIDs(&graph)
	if err = (&service.FlowService{}).SaveGraph(ctx, graph); err != nil {
		t.Fatal(err)
	}
	if _, err = (&service.VersionService{}).Publish(ctx, flow.UUID, 0); err != nil {
		t.Fatal(err)
	}
	if err = global.KMA_DB.Where("id = ?", flow.ID).Find(&flow).Error; err != nil {
		t.Fatal(err)
	}
	legacyVersionID := flow.CurrentVersionID

	if err = SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	if err = global.KMA_DB.Where("id = ?", flow.ID).Find(&flow).Error; err != nil {
		t.Fatal(err)
	}
	if flow.CurrentVersionID == legacyVersionID {
		t.Fatal("旧的固定角色办理人配置没有生成新的发布版本")
	}
	migratedGraph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
	if err != nil {
		t.Fatal(err)
	}
	assertDefaultStageAssigneesStart(t, migratedGraph)
	assertDefaultGraphRejectReturnDesign(t, migratedGraph)
	assertDefaultGraphRejectDecisions(t, migratedGraph)
	assertDefaultGraphDecisionSpacing(t, migratedGraph)
	assertDefaultGraphSingleRow(t, migratedGraph)
	for _, node := range migratedGraph.Nodes {
		if strings.Contains(node.ID, ".stage.") && node.Data.Description != "运营自定义审批说明" {
			t.Fatalf("迁移不应覆盖节点其他运营配置: %+v", node.Data)
		}
	}

	var versionCount int64
	if err = global.KMA_DB.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flow.UUID).Count(&versionCount).Error; err != nil {
		t.Fatal(err)
	}
	if versionCount != 4 {
		t.Fatalf("旧配置升级后应保留历史版本并新增一个发布版本和草稿，实际 %d", versionCount)
	}
	if err = SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	var repeatedCount int64
	if err = global.KMA_DB.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flow.UUID).Count(&repeatedCount).Error; err != nil {
		t.Fatal(err)
	}
	if repeatedCount != versionCount {
		t.Fatalf("重复初始化不应继续生成版本: before=%d after=%d", versionCount, repeatedCount)
	}
}

func TestDefaultNodeUsesRegisteredShapeDimensions(t *testing.T) {
	tests := []struct {
		shape      string
		wantWidth  int
		wantHeight int
	}{
		{shape: model.START_NODE, wantWidth: 56, wantHeight: 56},
		{shape: model.END_SUCCESS_NODE, wantWidth: 56, wantHeight: 56},
		{shape: model.END_FAIL_NODE, wantWidth: 56, wantHeight: 56},
		{shape: model.DECISION_NODE, wantWidth: 56, wantHeight: 56},
		{shape: model.PARALLEL_NODE, wantWidth: 56, wantHeight: 56},
		{shape: model.MERGE_NODE, wantWidth: 56, wantHeight: 56},
		{shape: model.EVENT_NODE, wantWidth: 80, wantHeight: 56},
		{shape: model.HTTP_NODE, wantWidth: 80, wantHeight: 56},
		{shape: model.SCRIPT_NODE, wantWidth: 80, wantHeight: 56},
	}
	for _, tt := range tests {
		t.Run(tt.shape, func(t *testing.T) {
			node := defaultNode("node", tt.shape, "节点", 0, defaultNodeData("节点"))
			var size struct {
				Width  int `json:"width"`
				Height int `json:"height"`
			}
			if err := json.Unmarshal(node.Size, &size); err != nil {
				t.Fatal(err)
			}
			if size.Width != tt.wantWidth || size.Height != tt.wantHeight {
				t.Fatalf("shape=%s size=%dx%d, want=%dx%d", tt.shape, size.Width, size.Height, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}

func TestSeedDefaultFlowsUpgradesParallelSigningOnUntouchedStages(t *testing.T) {
	newFlowSeedDB(t)
	ctx := datascope.WithSystem(context.Background())
	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}

	flows := make(map[string]model.Flow, 2)
	for _, code := range []string{"builtin.expense", "builtin.purchase"} {
		var flow model.Flow
		if err := global.KMA_DB.Where("code = ?", code).Find(&flow).Error; err != nil {
			t.Fatal(err)
		}
		flows[code] = flow
		graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
		if err != nil {
			t.Fatal(err)
		}
		restoreLegacyParallelSigning(&graph)
		resetGraphPersistenceIDs(&graph)
		if err = (&service.FlowService{}).SaveGraph(ctx, graph); err != nil {
			t.Fatal(err)
		}
	}

	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	upgradedVersions := make(map[string]uint, len(flows))
	for code, flow := range flows {
		graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
		if err != nil {
			t.Fatal(err)
		}
		assertDefaultGraphParallelSigning(t, code, graph)
		if err = global.KMA_DB.Where("id = ?", flow.ID).Find(&flow).Error; err != nil {
			t.Fatal(err)
		}
		if flow.CurrentVersionID == flows[code].CurrentVersionID {
			t.Errorf("并行会签配置升级后应生成新的发布版本: flow=%s", code)
		}
		upgradedVersions[code] = flow.CurrentVersionID
	}

	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	for code, flow := range flows {
		if err := global.KMA_DB.Where("id = ?", flow.ID).Find(&flow).Error; err != nil {
			t.Fatal(err)
		}
		if flow.CurrentVersionID != upgradedVersions[code] {
			t.Errorf("重复初始化不应继续生成并行会签版本: flow=%s before=%d after=%d", code, upgradedVersions[code], flow.CurrentVersionID)
		}
	}
}

func TestSeedDefaultFlowsKeepsCustomizedParallelSigningStage(t *testing.T) {
	newFlowSeedDB(t)
	ctx := datascope.WithSystem(context.Background())
	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}

	flows := make(map[string]model.Flow, 2)
	for code, mutate := range map[string]func(*model.NodeData){
		"builtin.expense": func(data *model.NodeData) {
			data.SignMode = "ratio"
			data.RequiredCount = 1
		},
		"builtin.purchase": func(data *model.NodeData) {
			data.RejectMode = "impossible"
		},
	} {
		var flow model.Flow
		if err := global.KMA_DB.Where("code = ?", code).Find(&flow).Error; err != nil {
			t.Fatal(err)
		}
		flows[code] = flow
		graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
		if err != nil {
			t.Fatal(err)
		}
		for index := range graph.Nodes {
			if graph.Nodes[index].ID == code+".stage.2" {
				mutate(&graph.Nodes[index].Data)
			}
		}
		resetGraphPersistenceIDs(&graph)
		if err = (&service.FlowService{}).SaveGraph(ctx, graph); err != nil {
			t.Fatal(err)
		}
	}

	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	for code, flow := range flows {
		graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
		if err != nil {
			t.Fatal(err)
		}
		for _, node := range graph.Nodes {
			if node.ID != code+".stage.2" {
				continue
			}
			switch code {
			case "builtin.expense":
				if node.Data.SignMode != "ratio" || node.Data.RequiredCount != 1 || !strings.Contains(node.Data.Title, "全员通过") {
					t.Fatalf("初始化覆盖了运营自定义的签署模式: %+v", node.Data)
				}
			case "builtin.purchase":
				if node.Data.RejectMode != "impossible" || !strings.Contains(node.Data.Title, "任一通过") {
					t.Fatalf("初始化覆盖了运营自定义的拒绝判定: %+v", node.Data)
				}
			}
		}
		if err = global.KMA_DB.Where("id = ?", flow.ID).Find(&flow).Error; err != nil {
			t.Fatal(err)
		}
		if flow.CurrentVersionID != flows[code].CurrentVersionID {
			t.Errorf("运营自定义审批策略不应触发新的发布版本: flow=%s", code)
		}
	}
}

func TestSeedDefaultFlowsKeepsLegacyStageWithCustomApprovalPolicy(t *testing.T) {
	newFlowSeedDB(t)
	ctx := datascope.WithSystem(context.Background())
	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}

	flows := make(map[string]model.Flow, 2)
	for _, code := range []string{"builtin.expense", "builtin.purchase"} {
		var flow model.Flow
		if err := global.KMA_DB.Where("code = ?", code).Find(&flow).Error; err != nil {
			t.Fatal(err)
		}
		flows[code] = flow
		graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
		if err != nil {
			t.Fatal(err)
		}
		restoreLegacyParallelSigning(&graph)
		for index := range graph.Nodes {
			switch graph.Nodes[index].ID {
			case "builtin.expense.stage.2":
				graph.Nodes[index].Data.SignMode = "ratio"
				graph.Nodes[index].Data.RequiredCount = 1
			case "builtin.purchase.stage.2":
				graph.Nodes[index].Data.RejectMode = "impossible"
			}
		}
		resetGraphPersistenceIDs(&graph)
		if err = (&service.FlowService{}).SaveGraph(ctx, graph); err != nil {
			t.Fatal(err)
		}
	}

	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	for code, flow := range flows {
		graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
		if err != nil {
			t.Fatal(err)
		}
		for _, node := range graph.Nodes {
			if node.ID != code+".stage.2" {
				continue
			}
			switch code {
			case "builtin.expense":
				if node.Data.Title != "财务复核" || node.Data.SignMode != "ratio" || node.Data.RequiredCount != 1 {
					t.Fatalf("旧节点被运营改过签署模式后仍被升级: %+v", node.Data)
				}
			case "builtin.purchase":
				if node.Data.Title != "采购审核" || node.Data.RejectMode != "impossible" {
					t.Fatalf("旧节点被运营改过拒绝判定后仍被升级: %+v", node.Data)
				}
			}
		}
		if err = global.KMA_DB.Where("id = ?", flow.ID).Find(&flow).Error; err != nil {
			t.Fatal(err)
		}
		if flow.CurrentVersionID != flows[code].CurrentVersionID {
			t.Errorf("运营自定义审批策略不应触发新的发布版本: flow=%s", code)
		}
	}
}

func TestSeedDefaultFlowsUpgradesUntouchedLegacyGraphOnce(t *testing.T) {
	newFlowSeedDB(t)
	ctx := datascope.WithSystem(context.Background())
	flow := createLegacyLeaveDefinition(t, ctx, false)

	var before int64
	if err := global.KMA_DB.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flow.UUID).Count(&before).Error; err != nil {
		t.Fatal(err)
	}
	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
	if err != nil {
		t.Fatal(err)
	}
	assertPremiumDefaultGraph(t, flow.Code, graph)
	assertDefaultGraphRejectReturnDesign(t, graph)
	assertDefaultGraphRejectDecisions(t, graph)
	assertDefaultGraphDecisionSpacing(t, graph)
	assertDefaultGraphSingleRow(t, graph)

	var upgraded int64
	if err = global.KMA_DB.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flow.UUID).Count(&upgraded).Error; err != nil {
		t.Fatal(err)
	}
	if upgraded != before+1 {
		t.Fatalf("旧模板升级应只新增一个草稿版本，before=%d after=%d", before, upgraded)
	}
	if err = SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	var repeated int64
	if err = global.KMA_DB.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flow.UUID).Count(&repeated).Error; err != nil {
		t.Fatal(err)
	}
	if repeated != upgraded {
		t.Fatalf("重复启动不应再次升级内置流程: before=%d after=%d", upgraded, repeated)
	}
}

func TestSeedDefaultFlowsAddsRejectDecisionsToExistingDefaultGraphs(t *testing.T) {
	newFlowSeedDB(t)
	ctx := datascope.WithSystem(context.Background())
	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}

	var flow model.Flow
	if err := global.KMA_DB.Where("code = ?", "builtin.leave").Find(&flow).Error; err != nil {
		t.Fatal(err)
	}
	graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
	if err != nil {
		t.Fatal(err)
	}
	stripRejectDecisions(&graph)
	resetGraphPersistenceIDs(&graph)
	if err = (&service.FlowService{}).SaveGraph(ctx, graph); err != nil {
		t.Fatal(err)
	}
	beforeVersion := flow.CurrentVersionID

	if err = SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	upgraded, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
	if err != nil {
		t.Fatal(err)
	}
	assertDefaultGraphRejectDecisions(t, upgraded)
	assertDefaultGraphDecisionSpacing(t, upgraded)
	assertDefaultGraphSingleRow(t, upgraded)
	if err = global.KMA_DB.Where("id = ?", flow.ID).Find(&flow).Error; err != nil {
		t.Fatal(err)
	}
	if flow.CurrentVersionID == beforeVersion {
		t.Fatal("旧流程补决策节点后应发布新的版本")
	}

	var versionCount int64
	if err = global.KMA_DB.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flow.UUID).Count(&versionCount).Error; err != nil {
		t.Fatal(err)
	}
	if err = SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	var repeated int64
	if err = global.KMA_DB.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flow.UUID).Count(&repeated).Error; err != nil {
		t.Fatal(err)
	}
	if repeated != versionCount {
		t.Fatalf("重复初始化不应继续补决策节点: before=%d after=%d", versionCount, repeated)
	}
}

func TestSeedDefaultFlowsNormalizesDecisionLayout(t *testing.T) {
	newFlowSeedDB(t)
	ctx := datascope.WithSystem(context.Background())
	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}

	var flow model.Flow
	if err := global.KMA_DB.Where("code = ?", "builtin.leave").Find(&flow).Error; err != nil {
		t.Fatal(err)
	}
	graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
	if err != nil {
		t.Fatal(err)
	}
	restoreLegacyDefaultLayout(&graph, defaultFlowSpecs()[0])
	resetGraphPersistenceIDs(&graph)
	if err = (&service.FlowService{}).SaveGraph(ctx, graph); err != nil {
		t.Fatal(err)
	}
	beforeVersion := flow.CurrentVersionID

	if err = SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	upgraded, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
	if err != nil {
		t.Fatal(err)
	}
	assertDefaultGraphDecisionSpacing(t, upgraded)
	assertDefaultGraphSingleRow(t, upgraded)
	if err = global.KMA_DB.Where("id = ?", flow.ID).Find(&flow).Error; err != nil {
		t.Fatal(err)
	}
	if flow.CurrentVersionID == beforeVersion {
		t.Fatal("旧版紧凑布局应生成新的发布版本")
	}

	var versionCount int64
	if err = global.KMA_DB.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flow.UUID).Count(&versionCount).Error; err != nil {
		t.Fatal(err)
	}
	if err = SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	var repeated int64
	if err = global.KMA_DB.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flow.UUID).Count(&repeated).Error; err != nil {
		t.Fatal(err)
	}
	if repeated != versionCount {
		t.Fatalf("重复初始化不应再次调整布局: before=%d after=%d", versionCount, repeated)
	}
}

func TestSeedDefaultFlowsDoesNotReplaceCustomizedLegacyGraph(t *testing.T) {
	newFlowSeedDB(t)
	ctx := datascope.WithSystem(context.Background())
	flow := createLegacyLeaveDefinition(t, ctx, true)

	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	graph, err := (&service.FlowService{}).FindGraph(ctx, flow.UUID.String())
	if err != nil {
		t.Fatal(err)
	}
	stageCount := 0
	for _, node := range graph.Nodes {
		if strings.Contains(node.ID, ".stage.") {
			stageCount++
			if node.Data.Description != "运营自定义说明" {
				t.Fatalf("初始化覆盖了用户节点说明: %+v", node.Data)
			}
		}
	}
	if stageCount != 1 {
		t.Fatalf("用户改过的旧流程不应被整体替换，实际阶段数 %d", stageCount)
	}
}

func TestSeedDefaultFlowsIsIdempotentAndDoesNotOverwriteOperations(t *testing.T) {
	newFlowSeedDB(t)
	ctx := context.Background()
	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	var flow model.Flow
	if err := global.KMA_DB.Where("code = ?", "builtin.leave").Find(&flow).Error; err != nil {
		t.Fatal(err)
	}
	if err := global.KMA_DB.Model(&flow).Update("name", "自定义请假流程").Error; err != nil {
		t.Fatal(err)
	}
	if err := global.KMA_DB.Model(new(model.FlowGrant)).
		Where("flow_uuid = ? AND authority_id = ?", flow.UUID, 888).
		Update("can_start", false).Error; err != nil {
		t.Fatal(err)
	}

	if err := SeedDefaultFlows(ctx); err != nil {
		t.Fatal(err)
	}
	var flowCount, versionCount, grantCount int64
	global.KMA_DB.Model(new(model.Flow)).Count(&flowCount)
	global.KMA_DB.Model(new(model.FlowVersion)).Count(&versionCount)
	global.KMA_DB.Model(new(model.FlowGrant)).Count(&grantCount)
	if flowCount != 5 || versionCount != 10 || grantCount != 5 {
		t.Fatalf("重复播种产生重复数据: flow=%d version=%d grant=%d", flowCount, versionCount, grantCount)
	}
	if err := global.KMA_DB.Where("code = ?", "builtin.leave").Find(&flow).Error; err != nil {
		t.Fatal(err)
	}
	if flow.Name != "自定义请假流程" {
		t.Fatalf("重复播种覆盖了流程名称: %s", flow.Name)
	}
	var grant model.FlowGrant
	if err := global.KMA_DB.Where("flow_uuid = ? AND authority_id = ?", flow.UUID, 888).Find(&grant).Error; err != nil {
		t.Fatal(err)
	}
	if grant.CanStart {
		t.Fatal("重复播种覆盖了管理员对授权的运营修改")
	}
}

func newFlowSeedDB(t *testing.T) {
	t.Helper()
	testutil.NewMemoryDB(t,
		new(model.Flow),
		new(model.Graph),
		new(model.Node),
		new(model.NodeData),
		new(model.Edge),
		new(model.EdgeData),
		new(model.Source),
		new(model.Target),
		new(model.FlowVersion),
		new(model.FlowGrant),
		new(model.TransitionExample),
		new(system.SysAuthority),
		new(system.SysUser),
		new(system.SysUserAuthority),
	)
	if err := global.KMA_DB.Create(&system.SysAuthority{AuthorityId: 888, AuthorityName: "管理员"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := global.KMA_DB.Create(&system.SysUser{Username: "admin", AuthorityId: 888, Enable: 1}).Error; err != nil {
		t.Fatal(err)
	}
}

func stripRejectDecisions(graph *model.Graph) {
	decisionIDs := make(map[string]struct{})
	for _, node := range graph.Nodes {
		if node.Shape == model.DECISION_NODE {
			decisionIDs[node.ID] = struct{}{}
		}
	}
	if len(decisionIDs) == 0 {
		return
	}

	for i := range graph.Edges {
		edge := &graph.Edges[i]
		if edge.Source == nil || edge.Target == nil {
			continue
		}
		if _, ok := decisionIDs[edge.Source.Cell]; ok {
			continue
		}
		if _, ok := decisionIDs[edge.Target.Cell]; !ok {
			continue
		}
		passTarget := ""
		for _, candidate := range graph.Edges {
			if candidate.Source == nil || candidate.Target == nil || candidate.Source.Cell != edge.Target.Cell {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(candidate.Data.Logic), "reject") {
				continue
			}
			passTarget = candidate.Target.Cell
			break
		}
		if passTarget != "" {
			edge.Target.Cell = passTarget
			edge.Data.Title = "通过"
		}
	}

	nodes := make([]model.Node, 0, len(graph.Nodes))
	for _, node := range graph.Nodes {
		if _, ok := decisionIDs[node.ID]; ok {
			continue
		}
		nodes = append(nodes, node)
	}
	edges := make([]model.Edge, 0, len(graph.Edges))
	for _, edge := range graph.Edges {
		if edge.Source != nil {
			if _, ok := decisionIDs[edge.Source.Cell]; ok {
				continue
			}
		}
		if edge.Target != nil {
			if _, ok := decisionIDs[edge.Target.Cell]; ok {
				continue
			}
		}
		edges = append(edges, edge)
	}
	graph.Nodes = nodes
	graph.Edges = edges
}

func createLegacyLeaveDefinition(t *testing.T, ctx context.Context, customized bool) model.Flow {
	t.Helper()
	spec := defaultFlowSpecs()[0]
	flow := model.Flow{
		UUID: spec.UUID, Code: spec.Code, Name: spec.Name,
		Category: spec.Category, Desc: spec.Description,
	}
	if err := (&service.FlowService{}).CreateFlow(ctx, &flow); err != nil {
		t.Fatal(err)
	}
	submitData := defaultNodeData(spec.SubmitTitle)
	submitData.AssigneeMode = "initiator"
	submitData.AssigneeScope = jsonData(model.AssigneeScope{Type: "initiator"})
	submitData.AllowRollback = false
	submitData.FormSchema = jsonData(map[string]any{"fields": legacyDefaultFields(spec)})
	stageData := defaultNodeData("审批")
	stageData.AssigneeMode = "start"
	stageData.AssigneeScope = jsonData(model.AssigneeScope{Type: "user", IDs: []uint{}})
	stageData.RejectPolicy = "to_start"
	stageData.AllowAddSign = true
	stageData.AllowTransfer = true
	if customized {
		stageData.Description = "运营自定义说明"
	}
	graph := model.Graph{
		FlowUUID: flow.UUID.String(),
		Nodes: []model.Node{
			defaultNode(spec.Code+".start", model.START_NODE, "开始", 40, defaultNodeData("开始")),
			defaultNode(spec.Code+".submit", model.EVENT_NODE, spec.SubmitTitle, 200, submitData),
			defaultNode(spec.Code+".stage.1", model.EVENT_NODE, "审批", 380, stageData),
			defaultNode(spec.Code+".end", model.END_SUCCESS_NODE, "完成", 560, defaultNodeData("完成")),
		},
		Edges: []model.Edge{
			defaultEdge(spec.Code+".edge.1", spec.Code+".start", spec.Code+".submit"),
			defaultEdge(spec.Code+".edge.2", spec.Code+".submit", spec.Code+".stage.1"),
			defaultEdge(spec.Code+".edge.3", spec.Code+".stage.1", spec.Code+".end"),
		},
	}
	if err := (&service.FlowService{}).SaveGraph(ctx, graph); err != nil {
		t.Fatal(err)
	}
	if _, err := (&service.VersionService{}).Publish(ctx, flow.UUID, 0); err != nil {
		t.Fatal(err)
	}
	return flow
}

func assertDefaultStageAssigneesStart(t *testing.T, graph model.Graph) {
	t.Helper()
	found := 0
	for _, node := range graph.Nodes {
		if !strings.Contains(node.ID, ".stage.") {
			continue
		}
		found++
		if node.Data.AssigneeMode != "start" {
			t.Errorf("默认审批节点应由发起时指定办理人: node=%s mode=%s", node.ID, node.Data.AssigneeMode)
		}
		var scope model.AssigneeScope
		if err := json.Unmarshal(node.Data.AssigneeScope, &scope); err != nil {
			t.Fatal(err)
		}
		if scope.Type != "user" || len(scope.IDs) != 0 {
			t.Errorf("默认审批节点不应保留固定办理人: node=%s scope=%+v", node.ID, scope)
		}
	}
	if found == 0 {
		t.Fatal("默认流程缺少审批节点")
	}
}

func assertDefaultGraphRejectReturnDesign(t *testing.T, graph model.Graph) {
	t.Helper()
	nodeOrder := make(map[string]int, len(graph.Nodes))
	for index, node := range graph.Nodes {
		nodeOrder[node.ID] = index
	}
	for _, node := range graph.Nodes {
		if strings.Contains(node.ID, ".stage.") {
			if node.Data.RejectPolicy != "to_node" {
				t.Errorf("默认审批节点应使用指定节点驳回: node=%s policy=%s", node.ID, node.Data.RejectPolicy)
			}
			targetIndex, exists := nodeOrder[node.Data.RejectTargetNodeID]
			if !exists || targetIndex >= nodeOrder[node.ID] || graph.Nodes[targetIndex].Shape != model.EVENT_NODE {
				t.Errorf("默认审批节点应指向更早的人工节点: node=%s target=%s", node.ID, node.Data.RejectTargetNodeID)
			}
		}
		if node.Shape != model.START_NODE && !model.IsEndNodeShape(node.Shape) {
			continue
		}
		var size struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		}
		if err := json.Unmarshal(node.Size, &size); err != nil {
			t.Fatal(err)
		}
		if size.Width != 56 || size.Height != 56 {
			t.Errorf("圆形节点保存尺寸应为 56x56: node=%s shape=%s size=%dx%d", node.ID, node.Shape, size.Width, size.Height)
		}
	}
}

func assertDefaultGraphDecisionSpacing(t *testing.T, graph model.Graph) {
	t.Helper()
	nodeByID := make(map[string]model.Node, len(graph.Nodes))
	for _, node := range graph.Nodes {
		nodeByID[node.ID] = node
	}
	for _, node := range graph.Nodes {
		if !strings.Contains(node.ID, ".stage.") {
			continue
		}
		var decisionID string
		for _, edge := range graph.Edges {
			if edge.Source != nil && edge.Source.Cell == node.ID && edge.Target != nil {
				decisionID = edge.Target.Cell
				break
			}
		}
		decision := nodeByID[decisionID]
		if decision.Shape != model.DECISION_NODE {
			continue
		}
		passTargetID := ""
		for _, edge := range graph.Edges {
			if edge.Source == nil || edge.Source.Cell != decisionID || edge.Target == nil {
				continue
			}
			if !strings.EqualFold(strings.TrimSpace(edge.Data.Logic), "reject") {
				passTargetID = edge.Target.Cell
				break
			}
		}
		next := nodeByID[passTargetID]
		if next.ID == "" {
			t.Errorf("决策节点缺少通过分支: node=%s", decisionID)
			continue
		}
		stageGap := nodePosition(decision.Position).X - nodePosition(node.Position).X - defaultEventNodeWidth
		passGap := nodePosition(next.Position).X - nodePosition(decision.Position).X - defaultDecisionWidth
		if stageGap < defaultNodeMinGap || passGap < defaultNodeMinGap {
			t.Errorf(
				"决策节点两侧间距过小: stage=%s stageGap=%d passGap=%d",
				node.ID, stageGap, passGap,
			)
		}
	}
}

// restoreLegacyDefaultLayout 还原旧版「紧凑横向间距 + 阶梯纵向布局」，
// 用于验证初始化会把默认流程重新拉平到同一行。
func restoreLegacyDefaultLayout(graph *model.Graph, spec defaultFlowSpec) {
	target := make(map[string]nodePositionXY, len(spec.Stages)*2+1)
	for index := range spec.Stages {
		stageX := defaultFlowStartX + index*legacyDefaultFlowPitch
		stageY := 130
		if index%2 == 1 {
			stageY = 330
		}
		target[fmt.Sprintf("%s.stage.%d", spec.Code, index+1)] = nodePositionXY{X: stageX, Y: stageY}
		target[fmt.Sprintf("%s.decision.%d", spec.Code, index+1)] = nodePositionXY{X: stageX + 95, Y: stageY}
	}
	target[spec.Code+".end"] = nodePositionXY{
		X: defaultFlowStartX + len(spec.Stages)*legacyDefaultFlowPitch,
		Y: defaultFlowRowY,
	}
	for index := range graph.Nodes {
		position, exists := target[graph.Nodes[index].ID]
		if !exists {
			continue
		}
		graph.Nodes[index].Position = jsonData(position)
	}
}

func assertDefaultGraphRejectDecisions(t *testing.T, graph model.Graph) {
	t.Helper()
	nodeShapes := make(map[string]string, len(graph.Nodes))
	for _, node := range graph.Nodes {
		nodeShapes[node.ID] = node.Shape
	}
	for _, node := range graph.Nodes {
		if !strings.Contains(node.ID, ".stage.") {
			continue
		}
		var outgoing []model.Edge
		for _, edge := range graph.Edges {
			if edge.Source != nil && edge.Source.Cell == node.ID {
				outgoing = append(outgoing, edge)
			}
		}
		if len(outgoing) != 1 || outgoing[0].Target == nil {
			t.Errorf("审批事件节点应只有一个出口: node=%s outgoing=%d", node.ID, len(outgoing))
			continue
		}
		decisionID := outgoing[0].Target.Cell
		if nodeShapes[decisionID] != model.DECISION_NODE {
			t.Errorf("审批事件节点后应连接决策节点: node=%s target=%s shape=%s", node.ID, decisionID, nodeShapes[decisionID])
			continue
		}
		passCount, rejectCount := 0, 0
		for _, edge := range graph.Edges {
			if edge.Source == nil || edge.Source.Cell != decisionID {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(edge.Data.Logic), "reject") {
				rejectCount++
			} else {
				passCount++
			}
		}
		if passCount != 1 || rejectCount != 1 {
			t.Errorf("决策节点应有一个通过分支和一个驳回分支: node=%s pass=%d reject=%d", decisionID, passCount, rejectCount)
		}
	}
}

func assertPremiumDefaultGraph(t *testing.T, code string, graph model.Graph) {
	t.Helper()
	wantStageCount := map[string]int{
		"builtin.leave":    2,
		"builtin.expense":  3,
		"builtin.purchase": 4,
		"builtin.contract": 4,
		"builtin.payment":  4,
	}[code]
	stageCount := 0
	for _, node := range graph.Nodes {
		if !strings.Contains(node.ID, ".stage.") {
			continue
		}
		stageCount++
		if strings.TrimSpace(node.Data.Description) == "" {
			t.Errorf("高级内置流程节点应有业务说明: flow=%s node=%s", code, node.ID)
		}
		if node.Data.TimeoutMinutes <= 0 {
			t.Errorf("高级内置流程节点应配置处理时限: flow=%s node=%s", code, node.ID)
		}
	}
	if stageCount != wantStageCount {
		t.Errorf("高级内置流程阶段数不正确: flow=%s got=%d want=%d", code, stageCount, wantStageCount)
	}
}

// assertDefaultGraphParallelSigning 校验两套示例流程分别演示或签与全员会签，
// 其余人工阶段仍保持引擎默认的或签配置。
func assertDefaultGraphParallelSigning(t *testing.T, code string, graph model.Graph) {
	t.Helper()
	expected, ok := map[string]struct {
		stageID       string
		signMode      string
		titleSuffix   string
		decisionID    string
		decisionTitle string
	}{
		"builtin.expense": {
			stageID: "builtin.expense.stage.2", signMode: "all", titleSuffix: "全员通过",
			decisionID: "builtin.expense.decision.2", decisionTitle: "财务会签（全员通过）结果",
		},
		"builtin.purchase": {
			stageID: "builtin.purchase.stage.2", signMode: "any", titleSuffix: "任一通过",
			decisionID: "builtin.purchase.decision.2", decisionTitle: "采购审核（任一通过）结果",
		},
	}[code]
	if !ok {
		return
	}

	found := false
	for _, node := range graph.Nodes {
		switch node.ID {
		case expected.stageID:
			found = true
			if node.Shape != model.EVENT_NODE {
				t.Errorf("并行会签阶段必须是人工节点: flow=%s node=%s shape=%s", code, node.ID, node.Shape)
			}
			if node.Data.SignMode != expected.signMode {
				t.Errorf("并行会签阶段签署模式不正确: flow=%s node=%s got=%s want=%s", code, node.ID, node.Data.SignMode, expected.signMode)
			}
			if node.Data.RejectMode != "any" {
				t.Errorf("并行会签阶段拒绝判定应为任意驳回: flow=%s node=%s got=%s", code, node.ID, node.Data.RejectMode)
			}
			if !strings.Contains(node.Data.Title, expected.titleSuffix) {
				t.Errorf("并行会签阶段标题应体现通过规则: flow=%s node=%s title=%s", code, node.ID, node.Data.Title)
			}
			if strings.TrimSpace(node.Data.Description) == "" {
				t.Errorf("并行会签阶段应有业务说明: flow=%s node=%s", code, node.ID)
			}
		case expected.decisionID:
			if node.Shape != model.DECISION_NODE || node.Data.Title != expected.decisionTitle {
				t.Errorf("并行会签决策节点标题应与阶段保持同步: flow=%s node=%s title=%s", code, node.ID, node.Data.Title)
			}
		default:
			if strings.Contains(node.ID, ".stage.") && node.Data.SignMode != "any" {
				t.Errorf("非示例阶段不应改变默认签署模式: flow=%s node=%s signMode=%s", code, node.ID, node.Data.SignMode)
			}
		}
	}
	if !found {
		t.Errorf("默认流程缺少并行会签示例阶段: flow=%s node=%s", code, expected.stageID)
	}
}

// restoreLegacyParallelSigning 还原并行会签示例上线前的线性节点配置，
// 用于验证存量默认流程会被幂等升级。
func restoreLegacyParallelSigning(graph *model.Graph) {
	for index := range graph.Nodes {
		switch graph.Nodes[index].ID {
		case "builtin.expense.stage.2":
			graph.Nodes[index].Data.Title = "财务复核"
			graph.Nodes[index].Data.Description = "检查票据合规、费用标准与会计科目"
			graph.Nodes[index].Data.SignMode = "any"
			graph.Nodes[index].Data.RejectMode = "any"
		case "builtin.purchase.stage.2":
			graph.Nodes[index].Data.Title = "采购审核"
			graph.Nodes[index].Data.Description = "校验供应策略、询价范围与合规要求"
			graph.Nodes[index].Data.SignMode = "any"
			graph.Nodes[index].Data.RejectMode = "any"
		case "builtin.expense.decision.2":
			graph.Nodes[index].Data.Title = "财务复核结果"
		case "builtin.purchase.decision.2":
			graph.Nodes[index].Data.Title = "采购审核结果"
		}
	}
}

func assertDefaultGraphSingleRow(t *testing.T, graph model.Graph) {
	t.Helper()
	for _, node := range graph.Nodes {
		if !strings.Contains(node.ID, ".stage.") && node.Shape != model.DECISION_NODE {
			continue
		}
		if y := nodePosition(node.Position).Y; y != defaultFlowRowY {
			t.Errorf("默认流程节点应排在同一行: node=%s y=%d want=%d", node.ID, y, defaultFlowRowY)
		}
	}
}
