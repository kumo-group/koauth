package initialize

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/pkg/gorm"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/plugin/flow/service"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/datatypes"
)

const defaultFlowAuthorityID uint = 888

type defaultFlowSpec struct {
	UUID              uuid.UUID
	Code              string
	Name              string
	Category          string
	Description       string
	SubmitTitle       string
	SubmitDescription string
	LegacyStages      []string
	Stages            []defaultStageSpec
	Fields            []map[string]any
}

type defaultStageSpec struct {
	Title             string
	Description       string
	TimeoutMinutes    int
	RejectTargetStage int
	// SignMode/RejectMode 仅用于需要演示并行会签的场景，留空时沿用引擎默认值 any。
	SignMode   string
	RejectMode string
	// PreviousTitle/PreviousDescription 用于识别仍保持旧默认配置的存量节点，
	// 升级并行会签配置时避免覆盖运营自定义内容。
	PreviousTitle       string
	PreviousDescription string
}

// SeedDefaultFlows creates the five production starter workflows and applies
// narrowly scoped, idempotent upgrades to their original default settings.
func SeedDefaultFlows(ctx context.Context) error {
	systemCtx := datascope.WithSystem(ctx)
	for _, spec := range defaultFlowSpecs() {
		if err := ensureDefaultFlow(systemCtx, spec); err != nil {
			return fmt.Errorf("初始化默认流程 %s 失败: %w", spec.Code, err)
		}
	}
	return nil
}

func ensureDefaultFlow(ctx context.Context, spec defaultFlowSpec) error {
	db := global.KMA_DB.WithContext(ctx)
	flowQuery := db.Model(new(model.Flow)).Where("uuid = ?", spec.UUID)
	var flowCount int64
	if err := flowQuery.Count(&flowCount).Error; err != nil {
		return err
	}
	var flow model.Flow
	if flowCount == 0 {
		flow = model.Flow{
			UUID: spec.UUID, Code: spec.Code, Name: spec.Name,
			Category: spec.Category, Desc: spec.Description,
		}
		if err := (&service.FlowService{}).CreateFlow(ctx, &flow); err != nil {
			return err
		}
	} else {
		result := flowQuery.Limit(1).Find(&flow)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
	}

	graphQuery := db.Model(new(model.Graph)).Where("flow_uuid = ?", spec.UUID.String())
	var graphCount int64
	if err := graphQuery.Count(&graphCount).Error; err != nil {
		return err
	}
	if graphCount == 0 {
		if err := (&service.FlowService{}).SaveGraph(ctx, buildDefaultGraph(spec)); err != nil {
			return err
		}
	}

	migrated := false
	if graphCount > 0 {
		graph, err := (&service.FlowService{}).FindGraph(ctx, spec.UUID.String())
		if err != nil {
			return err
		}
		if isUpgradeableLegacyDefaultGraph(graph, spec) {
			graph = buildDefaultGraph(spec)
			migrated = true
		} else {
			if migrateLegacyDefaultAssignees(&graph, spec) {
				migrated = true
			}
			if migrateLegacyDefaultNodeSizes(&graph, spec) {
				migrated = true
			}
			if migrateLegacyDefaultRejectPolicies(&graph, spec) {
				migrated = true
			}
			if migrateDefaultFlowSigning(&graph, spec) {
				migrated = true
			}
			if migrateLegacyDefaultRejectDecisions(&graph, spec) {
				migrated = true
			}
			if migrateDefaultFlowNodeLayout(&graph, spec) {
				migrated = true
			}
			if migrateDefaultFlowRowLayout(&graph, spec) {
				migrated = true
			}
		}
		if migrated {
			resetGraphPersistenceIDs(&graph)
			if err = (&service.FlowService{}).SaveGraph(ctx, graph); err != nil {
				return err
			}
		}
	}

	if flow.CurrentVersionID == 0 || migrated {
		if _, err := (&service.VersionService{}).Publish(ctx, spec.UUID, 0); err != nil {
			return err
		}
		result := flowQuery.Limit(1).Find(&flow)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
	}

	grantQuery := db.Model(new(model.FlowGrant)).Where("flow_uuid = ? AND authority_id = ?", spec.UUID, defaultFlowAuthorityID)
	var grantCount int64
	if err := grantQuery.Count(&grantCount).Error; err != nil {
		return err
	}
	if grantCount == 0 {
		grant := model.FlowGrant{
			FlowUUID: spec.UUID, AuthorityID: defaultFlowAuthorityID,
			CanStart: true, CanView: true, CanEdit: true, CanManage: true,
		}
		if err := db.Create(&grant).Error; err != nil {
			return err
		}
	}
	return nil
}

const (
	defaultFlowStartX      = 400
	defaultFlowStagePitch  = 250
	defaultFlowRowY        = 240
	legacyDefaultFlowPitch = 190
	defaultEventNodeWidth  = 80
	defaultDecisionWidth   = 56
	defaultNodeMinGap      = 50
)

func buildDefaultGraph(spec defaultFlowSpec) model.Graph {
	nodes := make([]model.Node, 0, len(spec.Stages)*2+3)
	nodes = append(nodes, defaultNodeAt(spec.Code+".start", model.START_NODE, "开始", 40, 240, defaultNodeData("开始")))
	submitData := defaultNodeData(spec.SubmitTitle)
	submitData.Description = spec.SubmitDescription
	submitData.AssigneeMode = "initiator"
	submitData.AssigneeScope = jsonData(model.AssigneeScope{Type: "initiator"})
	submitData.AllowRollback = false
	submitData.FormSchema = jsonData(map[string]any{"fields": spec.Fields})
	nodes = append(nodes, defaultNodeAt(spec.Code+".submit", model.EVENT_NODE, spec.SubmitTitle, 210, 240, submitData))

	stageIDs := make([]string, 0, len(spec.Stages))
	decisionIDs := make([]string, 0, len(spec.Stages))
	for index, stage := range spec.Stages {
		stageID := fmt.Sprintf("%s.stage.%d", spec.Code, index+1)
		decisionID := fmt.Sprintf("%s.decision.%d", spec.Code, index+1)
		stageIDs = append(stageIDs, stageID)
		decisionIDs = append(decisionIDs, decisionID)

		stageX := defaultFlowStartX + index*defaultFlowStagePitch
		nextX := defaultFlowStartX + (index+1)*defaultFlowStagePitch
		data := defaultNodeData(stage.Title)
		data.Description = stage.Description
		data.AssigneeMode = "start"
		data.AssigneeScope = jsonData(model.AssigneeScope{Type: "user", IDs: []uint{}})
		data.RejectPolicy = "to_node"
		data.RejectTargetNodeID = rejectTargetNodeID(spec, stage)
		data.TimeoutMinutes = stage.TimeoutMinutes
		if stage.SignMode != "" {
			data.SignMode = stage.SignMode
		}
		if stage.RejectMode != "" {
			data.RejectMode = stage.RejectMode
		}
		data.AllowAddSign = true
		data.AllowTransfer = true
		data.CCCanComment = true
		nodes = append(nodes, defaultNodeAt(
			stageID,
			model.EVENT_NODE,
			stage.Title,
			stageX,
			defaultFlowRowY,
			data,
		))
		nodes = append(nodes, defaultDecisionNode(decisionID, stage.Title+"结果", decisionNodeX(stageX, nextX), defaultFlowRowY))
	}
	endX := defaultFlowStartX + len(spec.Stages)*defaultFlowStagePitch
	nodes = append(nodes, defaultNodeAt(spec.Code+".end", model.END_SUCCESS_NODE, "完成", endX, 240, defaultNodeData("完成")))

	edges := make([]model.Edge, 0, len(nodes)-1+len(spec.Stages))
	edgeSeq := 0
	appendEdge := func(sourceID, targetID, title, logic string) {
		edgeSeq++
		edge := defaultEdge(fmt.Sprintf("%s.edge.%d", spec.Code, edgeSeq), sourceID, targetID, title)
		edge.Data.Logic = logic
		edges = append(edges, edge)
	}
	appendEdge(spec.Code+".start", spec.Code+".submit", "发起", "")
	appendEdge(spec.Code+".submit", stageIDs[0], "提交", "")
	for index := range spec.Stages {
		appendEdge(stageIDs[index], decisionIDs[index], "审批", "")
		nextID := spec.Code + ".end"
		if index+1 < len(spec.Stages) {
			nextID = stageIDs[index+1]
		}
		appendEdge(decisionIDs[index], nextID, "通过", "")
		appendEdge(decisionIDs[index], rejectTargetNodeID(spec, spec.Stages[index]), "驳回", "reject")
	}
	return model.Graph{FlowUUID: spec.UUID.String(), Nodes: nodes, Edges: edges}
}

func rejectTargetNodeID(spec defaultFlowSpec, stage defaultStageSpec) string {
	if stage.RejectTargetStage > 0 {
		return fmt.Sprintf("%s.stage.%d", spec.Code, stage.RejectTargetStage)
	}
	return spec.Code + ".submit"
}

func defaultDecisionNode(id, title string, x, y int) model.Node {
	data := defaultNodeData(title)
	data.AllowRollback = false
	return defaultNodeAt(id, model.DECISION_NODE, title, x, y, data)
}

// decisionNodeX 把决策节点放在审批节点和下一节点之间的空档中央，
// 让两侧连线和标签都有足够空间。
func decisionNodeX(stageX, nextX int) int {
	gap := nextX - stageX - defaultEventNodeWidth
	offset := defaultEventNodeWidth + (gap-defaultDecisionWidth)/2
	if offset < defaultEventNodeWidth+defaultNodeMinGap {
		offset = defaultEventNodeWidth + defaultNodeMinGap
	}
	return stageX + offset
}

func migrateLegacyDefaultAssignees(graph *model.Graph, spec defaultFlowSpec) bool {
	if graph == nil {
		return false
	}
	stageIDs := make(map[string]struct{}, len(spec.Stages))
	for index := range spec.Stages {
		stageIDs[fmt.Sprintf("%s.stage.%d", spec.Code, index+1)] = struct{}{}
	}

	migrated := false
	for index := range graph.Nodes {
		node := &graph.Nodes[index]
		if _, exists := stageIDs[node.ID]; !exists || !strings.EqualFold(strings.TrimSpace(node.Data.AssigneeMode), "fixed") {
			continue
		}
		var scope model.AssigneeScope
		if err := json.Unmarshal(node.Data.AssigneeScope, &scope); err != nil || scope.Type != "role" || !onlyDefaultAuthority(scope.IDs) {
			continue
		}
		node.Data.AssigneeMode = "start"
		node.Data.Assignee = jsonData([]uint{})
		node.Data.AssigneeScope = jsonData(model.AssigneeScope{Type: "user", IDs: []uint{}})
		migrated = true
	}
	return migrated
}

func isUpgradeableLegacyDefaultGraph(graph model.Graph, spec defaultFlowSpec) bool {
	if len(spec.LegacyStages) == 0 || len(graph.Nodes) != len(spec.LegacyStages)+3 || len(graph.Edges) != len(graph.Nodes)-1 {
		return false
	}
	nodeMap := make(map[string]model.Node, len(graph.Nodes))
	for _, node := range graph.Nodes {
		nodeMap[node.ID] = node
	}
	expectedIDs := []string{spec.Code + ".start", spec.Code + ".submit"}
	for index := range spec.LegacyStages {
		expectedIDs = append(expectedIDs, fmt.Sprintf("%s.stage.%d", spec.Code, index+1))
	}
	expectedIDs = append(expectedIDs, spec.Code+".end")
	for index, id := range expectedIDs {
		node, exists := nodeMap[id]
		if !exists {
			return false
		}
		expectedShape := model.EVENT_NODE
		expectedTitle := spec.SubmitTitle
		expectedX := 200
		switch {
		case index == 0:
			expectedShape, expectedTitle, expectedX = model.START_NODE, "开始", 40
		case index == len(expectedIDs)-1:
			expectedShape, expectedTitle = model.END_SUCCESS_NODE, "完成"
			expectedX = 380 + len(spec.LegacyStages)*180
		case index >= 2:
			expectedTitle = spec.LegacyStages[index-2]
			expectedX = 380 + (index-2)*180
		}
		if node.Shape != expectedShape || node.Data.Title != expectedTitle || strings.TrimSpace(node.Data.Description) != "" ||
			!isNodePosition(node.Position, expectedX, 220) {
			return false
		}
		if expectedShape == model.EVENT_NODE && !isNodeSize(node.Size, 80, 56) {
			return false
		}
		if expectedShape != model.EVENT_NODE && !isNodeSize(node.Size, 56, 56) && !isNodeSize(node.Size, 80, 56) {
			return false
		}
		if index == 1 && !jsonValuesEqual(node.Data.FormSchema, jsonData(map[string]any{"fields": legacyDefaultFields(spec)})) {
			return false
		}
		if index >= 2 && index < len(expectedIDs)-1 && !isDefaultLegacyStageConfiguration(node.Data) {
			return false
		}
	}
	edgeMap := make(map[string]model.Edge, len(graph.Edges))
	for _, edge := range graph.Edges {
		edgeMap[edge.ID] = edge
	}
	for index := 0; index < len(expectedIDs)-1; index++ {
		id := fmt.Sprintf("%s.edge.%d", spec.Code, index+1)
		edge, exists := edgeMap[id]
		if !exists || edge.Source == nil || edge.Target == nil || edge.Source.Cell != expectedIDs[index] || edge.Target.Cell != expectedIDs[index+1] {
			return false
		}
		if strings.TrimSpace(edge.Data.Title) != "" || strings.TrimSpace(edge.Data.Description) != "" ||
			strings.TrimSpace(edge.Data.Logic) != "" || strings.TrimSpace(edge.Data.Expression) != "" {
			return false
		}
	}
	return true
}

func isDefaultLegacyStageConfiguration(data model.NodeData) bool {
	policy := strings.ToLower(strings.TrimSpace(data.RejectPolicy))
	if policy != "" && policy != "to_prev" && policy != "to_start" {
		return false
	}
	if strings.TrimSpace(data.RejectTargetNodeID) != "" || data.TimeoutMinutes != 0 || data.CCCanComment || !data.AllowRollback {
		return false
	}
	mode := strings.ToLower(strings.TrimSpace(data.AssigneeMode))
	var scope model.AssigneeScope
	if err := json.Unmarshal(data.AssigneeScope, &scope); err != nil {
		return false
	}
	switch mode {
	case "start":
		return scope.Type == "user" && len(scope.IDs) == 0
	case "fixed":
		return scope.Type == "role" && onlyDefaultAuthority(scope.IDs)
	default:
		return false
	}
}

func isNodePosition(raw datatypes.JSON, x, y int) bool {
	var position struct {
		X int `json:"x"`
		Y int `json:"y"`
	}
	return json.Unmarshal(raw, &position) == nil && position.X == x && position.Y == y
}

func jsonValuesEqual(left, right datatypes.JSON) bool {
	var leftValue any
	var rightValue any
	if json.Unmarshal(left, &leftValue) != nil || json.Unmarshal(right, &rightValue) != nil {
		return false
	}
	return reflect.DeepEqual(leftValue, rightValue)
}

func legacyDefaultFields(spec defaultFlowSpec) []map[string]any {
	fieldKeys := map[string][]string{
		"builtin.leave":    {"leaveType", "startTime", "endTime", "days", "reason"},
		"builtin.expense":  {"amount", "expenseType", "invoiceNo", "description"},
		"builtin.purchase": {"itemName", "quantity", "budget", "expectedDate", "reason"},
		"builtin.contract": {"counterparty", "amount", "term", "riskNote"},
		"builtin.payment":  {"payee", "amount", "accountSuffix", "purpose"},
	}[spec.Code]
	wanted := make(map[string]struct{}, len(fieldKeys))
	for _, key := range fieldKeys {
		wanted[key] = struct{}{}
	}
	fields := make([]map[string]any, 0, len(fieldKeys))
	for _, field := range spec.Fields {
		key, _ := field["key"].(string)
		if _, exists := wanted[key]; exists {
			fields = append(fields, field)
		}
	}
	return fields
}

func migrateLegacyDefaultNodeSizes(graph *model.Graph, spec defaultFlowSpec) bool {
	if graph == nil {
		return false
	}
	targets := map[string]string{
		spec.Code + ".start": model.START_NODE,
		spec.Code + ".end":   model.END_SUCCESS_NODE,
	}
	migrated := false
	for index := range graph.Nodes {
		node := &graph.Nodes[index]
		expectedShape, exists := targets[node.ID]
		if !exists || node.Shape != expectedShape || !isNodeSize(node.Size, 80, 56) {
			continue
		}
		node.Size = jsonData(defaultNodeSize(node.Shape))
		migrated = true
	}
	return migrated
}

func migrateLegacyDefaultRejectPolicies(graph *model.Graph, spec defaultFlowSpec) bool {
	if graph == nil {
		return false
	}
	stageIDs := make(map[string]struct{}, len(spec.Stages))
	for index := range spec.Stages {
		stageIDs[fmt.Sprintf("%s.stage.%d", spec.Code, index+1)] = struct{}{}
	}
	migrated := false
	for index := range graph.Nodes {
		node := &graph.Nodes[index]
		if _, exists := stageIDs[node.ID]; !exists || node.Shape != model.EVENT_NODE {
			continue
		}
		policy := strings.ToLower(strings.TrimSpace(node.Data.RejectPolicy))
		if policy != "" && policy != "to_prev" {
			continue
		}
		node.Data.RejectPolicy = "to_start"
		migrated = true
	}
	return migrated
}

// migrateDefaultFlowSigning upgrades the starter stages that demonstrate
// parallel countersign. A stage still carrying the previous default title and
// description is safe to rewrite; operator-customized nodes are left untouched.
func migrateDefaultFlowSigning(graph *model.Graph, spec defaultFlowSpec) bool {
	if graph == nil {
		return false
	}
	migrated := false
	for index, stage := range spec.Stages {
		if stage.SignMode == "" {
			continue
		}
		nodeID := fmt.Sprintf("%s.stage.%d", spec.Code, index+1)
		var node *model.Node
		for nodeIndex := range graph.Nodes {
			if graph.Nodes[nodeIndex].ID == nodeID {
				node = &graph.Nodes[nodeIndex]
				break
			}
		}
		if node == nil || node.Shape != model.EVENT_NODE {
			continue
		}
		// 只升级仍完整保持旧默认配置的节点；标题、说明或审批策略任一被运营
		// 调整过都不再覆盖，避免启动时把自定义配置改回去并反复发布版本。
		if node.Data.Title != stage.PreviousTitle || node.Data.Description != stage.PreviousDescription {
			continue
		}
		if mode := strings.TrimSpace(node.Data.SignMode); mode != "" && mode != "any" {
			continue
		}
		if rejectMode := strings.TrimSpace(node.Data.RejectMode); rejectMode != "" && rejectMode != "any" {
			continue
		}

		node.Data.Title = stage.Title
		node.Data.Description = stage.Description
		node.Data.SignMode = stage.SignMode
		if stage.RejectMode != "" {
			node.Data.RejectMode = stage.RejectMode
		}
		migrated = true

		// 同步默认决策节点标题，保持画布文案一致；运营改过的标题保持不动。
		decisionID := fmt.Sprintf("%s.decision.%d", spec.Code, index+1)
		previousDecisionTitle := stage.PreviousTitle + "结果"
		for nodeIndex := range graph.Nodes {
			decision := &graph.Nodes[nodeIndex]
			if decision.ID == decisionID && decision.Shape == model.DECISION_NODE &&
				decision.Data.Title == previousDecisionTitle {
				decision.Data.Title = stage.Title + "结果"
				break
			}
		}
	}
	return migrated
}

// migrateLegacyDefaultRejectDecisions inserts a decision node between each
// approval node and its reject/approve branches. Older default graphs wired
// the rejection straight out of the approval event node, which violates the
// single-outgoing-edge rule for event nodes.
func migrateLegacyDefaultRejectDecisions(graph *model.Graph, spec defaultFlowSpec) bool {
	if graph == nil {
		return false
	}
	firstArtificialID := ""
	nodeIndex := make(map[string]int, len(graph.Nodes))
	nodeShapes := make(map[string]string, len(graph.Nodes))
	for index := range graph.Nodes {
		node := &graph.Nodes[index]
		nodeIndex[node.ID] = index
		nodeShapes[node.ID] = node.Shape
		if firstArtificialID == "" && node.Shape == model.EVENT_NODE {
			firstArtificialID = node.ID
		}
	}

	migrated := false
	for stageIndex := range spec.Stages {
		stageID := fmt.Sprintf("%s.stage.%d", spec.Code, stageIndex+1)
		decisionID := fmt.Sprintf("%s.decision.%d", spec.Code, stageIndex+1)
		index, exists := nodeIndex[stageID]
		if !exists || nodeShapes[stageID] != model.EVENT_NODE {
			continue
		}
		if _, exists = nodeIndex[decisionID]; exists {
			continue
		}
		stage := graph.Nodes[index]

		outgoingIndex := -1
		for edgeIndex := range graph.Edges {
			edge := &graph.Edges[edgeIndex]
			if edge.Source == nil || edge.Source.Cell != stageID {
				continue
			}
			if outgoingIndex >= 0 {
				outgoingIndex = -1
				break
			}
			outgoingIndex = edgeIndex
		}
		if outgoingIndex < 0 || graph.Edges[outgoingIndex].Target == nil {
			continue
		}
		nextID := graph.Edges[outgoingIndex].Target.Cell
		if nodeShapes[nextID] == model.DECISION_NODE {
			continue
		}

		targetID := legacyRejectTargetID(stage.Data, firstArtificialID)
		if targetID == "" || targetID == stageID || nodeShapes[targetID] != model.EVENT_NODE {
			continue
		}

		position := nodePosition(stage.Position)
		nextX := position.X + legacyDefaultFlowPitch
		if nextIndex, exists := nodeIndex[nextID]; exists {
			if nextPosition := nodePosition(graph.Nodes[nextIndex].Position); nextPosition.X > position.X {
				nextX = nextPosition.X
			}
		}
		graph.Nodes = append(graph.Nodes, defaultDecisionNode(
			decisionID, stage.Data.Title+"结果", decisionNodeX(position.X, nextX), position.Y,
		))
		nodeIndex[decisionID] = len(graph.Nodes) - 1
		nodeShapes[decisionID] = model.DECISION_NODE

		graph.Edges[outgoingIndex].Target.Cell = decisionID
		graph.Edges[outgoingIndex].Data.Title = "审批"
		passEdge := defaultEdge(stageID+".decision.pass", decisionID, nextID, "通过")
		rejectEdge := defaultEdge(stageID+".decision.reject", decisionID, targetID, "驳回")
		rejectEdge.Data.Logic = "reject"
		graph.Edges = append(graph.Edges, passEdge, rejectEdge)
		migrated = true
	}
	return migrated
}

// migrateDefaultFlowNodeLayout widens the original 190px stage pitch. The
// first decision-node migration kept that pitch, which left only a few pixels
// between an approval node and its decision and made edge labels overlap both.
func migrateDefaultFlowNodeLayout(graph *model.Graph, spec defaultFlowSpec) bool {
	if graph == nil || len(spec.Stages) == 0 {
		return false
	}
	nodeIndexByID := make(map[string]int, len(graph.Nodes))
	for index := range graph.Nodes {
		nodeIndexByID[graph.Nodes[index].ID] = index
	}
	for index := range spec.Stages {
		stageID := fmt.Sprintf("%s.stage.%d", spec.Code, index+1)
		nodeIndex, exists := nodeIndexByID[stageID]
		if !exists || nodePosition(graph.Nodes[nodeIndex].Position).X != defaultFlowStartX+index*legacyDefaultFlowPitch {
			return false
		}
	}

	moved := false
	for index := range spec.Stages {
		stageX := defaultFlowStartX + index*defaultFlowStagePitch
		stageID := fmt.Sprintf("%s.stage.%d", spec.Code, index+1)
		if setNodePositionX(&graph.Nodes[nodeIndexByID[stageID]], stageX) {
			moved = true
		}
		decisionID := fmt.Sprintf("%s.decision.%d", spec.Code, index+1)
		if nodeIndex, exists := nodeIndexByID[decisionID]; exists {
			if setNodePositionX(&graph.Nodes[nodeIndex], decisionNodeX(stageX, stageX+defaultFlowStagePitch)) {
				moved = true
			}
		}
	}
	if nodeIndex, exists := nodeIndexByID[spec.Code+".end"]; exists {
		if setNodePositionX(&graph.Nodes[nodeIndex], defaultFlowStartX+len(spec.Stages)*defaultFlowStagePitch) {
			moved = true
		}
	}
	return moved
}

// migrateDefaultFlowRowLayout puts every default-flow node on one horizontal
// row. Return lines are then routed above or below the row, instead of
// crossing through a zigzag layout.
func migrateDefaultFlowRowLayout(graph *model.Graph, spec defaultFlowSpec) bool {
	if graph == nil || len(spec.Stages) == 0 {
		return false
	}
	nodeIndexByID := make(map[string]int, len(graph.Nodes))
	for index := range graph.Nodes {
		nodeIndexByID[graph.Nodes[index].ID] = index
	}
	// 只处理仍保持默认横向排布的图，用户自行拖拽过的节点不强制归位。
	for index := range spec.Stages {
		stageID := fmt.Sprintf("%s.stage.%d", spec.Code, index+1)
		nodeIndex, exists := nodeIndexByID[stageID]
		if !exists || nodePosition(graph.Nodes[nodeIndex].Position).X != defaultFlowStartX+index*defaultFlowStagePitch {
			return false
		}
	}

	moved := false
	for index := range spec.Stages {
		stageID := fmt.Sprintf("%s.stage.%d", spec.Code, index+1)
		if alignNodeY(&graph.Nodes[nodeIndexByID[stageID]]) {
			moved = true
		}
		decisionID := fmt.Sprintf("%s.decision.%d", spec.Code, index+1)
		if nodeIndex, exists := nodeIndexByID[decisionID]; exists {
			if alignNodeY(&graph.Nodes[nodeIndex]) {
				moved = true
			}
		}
	}
	if nodeIndex, exists := nodeIndexByID[spec.Code+".end"]; exists {
		if alignNodeY(&graph.Nodes[nodeIndex]) {
			moved = true
		}
	}
	return moved
}

func alignNodeY(node *model.Node) bool {
	position := nodePosition(node.Position)
	if position.Y == defaultFlowRowY {
		return false
	}
	return setNodePosition(node, position.X, defaultFlowRowY)
}

func setNodePositionX(node *model.Node, x int) bool {
	return setNodePosition(node, x, nodePosition(node.Position).Y)
}

func setNodePosition(node *model.Node, x, y int) bool {
	position := nodePosition(node.Position)
	if position.X == x && position.Y == y {
		return false
	}
	node.Position = jsonData(nodePositionXY{X: x, Y: y})
	return true
}

func legacyRejectTargetID(data model.NodeData, firstArtificialID string) string {
	switch strings.ToLower(strings.TrimSpace(data.RejectPolicy)) {
	case "to_node":
		return strings.TrimSpace(data.RejectTargetNodeID)
	case "to_start":
		return firstArtificialID
	default:
		return ""
	}
}

type nodePositionXY struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func nodePosition(raw datatypes.JSON) nodePositionXY {
	var position nodePositionXY
	_ = json.Unmarshal(raw, &position)
	return position
}

func isNodeSize(raw datatypes.JSON, width, height int) bool {
	var size struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	}
	return json.Unmarshal(raw, &size) == nil && size.Width == width && size.Height == height
}

func onlyDefaultAuthority(ids []uint) bool {
	if len(ids) == 0 {
		return false
	}
	for _, id := range ids {
		if id != defaultFlowAuthorityID {
			return false
		}
	}
	return true
}

func resetGraphPersistenceIDs(graph *model.Graph) {
	graph.KMA_MODEL = gorm.KMA_MODEL{}
	for index := range graph.Nodes {
		graph.Nodes[index].PID = 0
		graph.Nodes[index].GraphID = 0
		graph.Nodes[index].Data.PID = 0
	}
	for index := range graph.Edges {
		graph.Edges[index].PID = 0
		graph.Edges[index].GraphID = 0
		graph.Edges[index].Data.PID = 0
		if graph.Edges[index].Source != nil {
			graph.Edges[index].Source.PID = 0
		}
		if graph.Edges[index].Target != nil {
			graph.Edges[index].Target.PID = 0
		}
	}
}

func defaultNode(id, shape, title string, x int, data model.NodeData) model.Node {
	return defaultNodeAt(id, shape, title, x, 220, data)
}

func defaultNodeAt(id, shape, title string, x, y int, data model.NodeData) model.Node {
	data.NodeID = id
	data.Name = id
	data.Title = title
	return model.Node{
		ID: id, Shape: shape, Visible: true,
		Position: jsonData(map[string]int{"x": x, "y": y}),
		Size:     jsonData(defaultNodeSize(shape)),
		Attrs:    jsonData(map[string]any{}),
		Ports:    jsonData(map[string]any{}),
		Data:     data,
	}
}

func defaultNodeSize(shape string) map[string]int {
	switch shape {
	case model.START_NODE, model.END_NODE, model.END_SUCCESS_NODE, model.END_FAIL_NODE,
		model.DECISION_NODE, model.PARALLEL_NODE, model.MERGE_NODE:
		return map[string]int{"width": 56, "height": 56}
	default:
		return map[string]int{"width": 80, "height": 56}
	}
}

func defaultNodeData(title string) model.NodeData {
	return model.NodeData{
		Title: title, AssigneeMode: "start",
		Assignee:      jsonData([]uint{}),
		AssigneeScope: jsonData(map[string]any{"type": "user", "ids": []uint{}}),
		FormSchema:    jsonData(map[string]any{}),
		FormRef:       jsonData(map[string]any{}),
		HTTPConfig:    jsonData(map[string]any{}),
		ScriptConfig:  jsonData(map[string]any{}),
		CCScope:       jsonData(map[string]any{}),
		AllowRollback: true,
		SignMode:      "any",
		RejectMode:    "any",
		RejectPolicy:  "to_prev",
	}
}

func defaultEdge(id, sourceID, targetID string, titles ...string) model.Edge {
	title := ""
	if len(titles) > 0 {
		title = titles[0]
	}
	return model.Edge{
		ID: id, Shape: "edge",
		Attrs:  jsonData(map[string]any{}),
		Data:   model.EdgeData{EdgeID: id, Title: title},
		Source: &model.Source{EdgeEndpoint: model.EdgeEndpoint{EdgeID: id, Cell: sourceID}},
		Target: &model.Target{EdgeEndpoint: model.EdgeEndpoint{EdgeID: id, Cell: targetID}},
	}
}

func jsonData(value any) datatypes.JSON {
	raw, _ := json.Marshal(value)
	return datatypes.JSON(raw)
}

func defaultFlowSpecs() []defaultFlowSpec {
	return []defaultFlowSpec{
		{
			UUID: uuid.MustParse("a1f10000-0000-4000-8000-000000000001"), Code: "builtin.leave", Name: "请假审批", Category: "人事",
			Description: "覆盖团队安排与考勤复核的员工请假审批", SubmitTitle: "提交请假", SubmitDescription: "填写假期类型、时间与工作交接安排",
			LegacyStages: []string{"审批"},
			Stages: []defaultStageSpec{
				{Title: "部门审批", Description: "评估工作安排、交接计划与团队容量", TimeoutMinutes: 1440, RejectTargetStage: 0},
				{Title: "人事复核", Description: "核验假期余额、考勤规则与申请完整性", TimeoutMinutes: 720, RejectTargetStage: 1},
			},
			Fields: []map[string]any{
				flowField("leaveType", "请假类型", "select", true, map[string]any{"options": valueOptions("年假", "annual", "事假", "personal", "病假", "sick")}),
				flowField("startTime", "开始时间", "datetime", true, nil),
				flowField("endTime", "结束时间", "datetime", true, nil),
				flowField("days", "请假天数", "number", true, nil),
				flowField("handover", "工作交接", "textarea", true, nil),
				flowField("reason", "请假原因", "textarea", true, nil),
			},
		},
		{
			UUID: uuid.MustParse("a1f10000-0000-4000-8000-000000000002"), Code: "builtin.expense", Name: "费用报销", Category: "财务",
			Description: "覆盖业务真实性、财务合规和出纳确认的费用报销流程", SubmitTitle: "提交报销", SubmitDescription: "登记费用明细、票据信息与归属事项",
			LegacyStages: []string{"财务审批"},
			Stages: []defaultStageSpec{
				{Title: "部门审核", Description: "确认费用真实性、业务归属与预算合理性", TimeoutMinutes: 1440, RejectTargetStage: 0},
				{
					Title: "财务会签（全员通过）", Description: "财务多人并行会签，全部办理人通过后才进入出纳确认，任一办理人驳回即驳回",
					TimeoutMinutes: 1440, RejectTargetStage: 1,
					SignMode: "all", RejectMode: "any",
					PreviousTitle: "财务复核", PreviousDescription: "检查票据合规、费用标准与会计科目",
				},
				{Title: "出纳确认", Description: "核对收款信息并确认报销付款安排", TimeoutMinutes: 720, RejectTargetStage: 2},
			},
			Fields: []map[string]any{
				flowField("amount", "报销金额", "number", true, nil),
				flowField("expenseType", "费用类别", "select", true, map[string]any{"options": valueOptions("差旅费", "travel", "办公费", "office", "其他", "other")}),
				flowField("occurredAt", "发生日期", "date", true, nil),
				flowField("invoiceNo", "发票号码", "text", true, nil),
				flowField("description", "费用说明", "textarea", true, nil),
			},
		},
		{
			UUID: uuid.MustParse("a1f10000-0000-4000-8000-000000000003"), Code: "builtin.purchase", Name: "采购申请", Category: "采购",
			Description: "从需求论证、采购审核到到货验收的完整采购闭环", SubmitTitle: "提交采购申请", SubmitDescription: "说明采购需求、预算依据与期望交付时间",
			LegacyStages: []string{"采购审批", "采购确认"},
			Stages: []defaultStageSpec{
				{Title: "需求审批", Description: "确认采购必要性、使用场景与预算来源", TimeoutMinutes: 1440, RejectTargetStage: 0},
				{
					Title: "采购审核（任一通过）", Description: "采购多人并行审批，任一办理人通过即进入采购确认，任一办理人驳回即驳回",
					TimeoutMinutes: 1440, RejectTargetStage: 1,
					SignMode: "any", RejectMode: "any",
					PreviousTitle: "采购审核", PreviousDescription: "校验供应策略、询价范围与合规要求",
				},
				{Title: "采购确认", Description: "确认供应商、成交条件与交付计划", TimeoutMinutes: 1440, RejectTargetStage: 2},
				{Title: "到货验收", Description: "记录到货质量、数量与最终验收结论", TimeoutMinutes: 2880, RejectTargetStage: 3},
			},
			Fields: []map[string]any{
				flowField("itemName", "采购物品", "text", true, nil),
				flowField("quantity", "数量", "number", true, nil),
				flowField("budget", "预算金额", "number", true, nil),
				flowField("budgetSource", "预算来源", "text", true, nil),
				flowField("expectedDate", "期望日期", "date", true, nil),
				flowField("reason", "采购说明", "textarea", true, nil),
			},
		},
		{
			UUID: uuid.MustParse("a1f10000-0000-4000-8000-000000000004"), Code: "builtin.contract", Name: "合同审批", Category: "法务",
			Description: "覆盖法务审查、业务确认、签署与归档的合同治理流程", SubmitTitle: "提交合同", SubmitDescription: "登记相对方、合同金额、期限与核心风险事项",
			LegacyStages: []string{"合同审批", "签署确认"},
			Stages: []defaultStageSpec{
				{Title: "法务审核", Description: "审查权责条款、违约责任与法律风险", TimeoutMinutes: 2880, RejectTargetStage: 0},
				{Title: "业务审批", Description: "确认商业条件、履约能力与预算承诺", TimeoutMinutes: 1440, RejectTargetStage: 1},
				{Title: "签署确认", Description: "核对定稿版本、授权代表与签署状态", TimeoutMinutes: 1440, RejectTargetStage: 2},
				{Title: "归档确认", Description: "确认用印文件、附件与归档编号完整", TimeoutMinutes: 2880, RejectTargetStage: 3},
			},
			Fields: []map[string]any{
				flowField("counterparty", "合同相对方", "text", true, nil),
				flowField("amount", "合同金额", "number", true, nil),
				flowField("contractType", "合同类型", "select", true, map[string]any{"options": valueOptions("采购合同", "purchase", "销售合同", "sales", "服务合同", "service")}),
				flowField("term", "合同期限", "text", true, nil),
				flowField("riskNote", "风险说明", "textarea", true, nil),
			},
		},
		{
			UUID: uuid.MustParse("a1f10000-0000-4000-8000-000000000005"), Code: "builtin.payment", Name: "付款审批", Category: "财务",
			Description: "从业务依据、财务复核到到账确认的资金支付闭环", SubmitTitle: "提交付款申请", SubmitDescription: "登记付款依据、收款账户与计划支付日期",
			LegacyStages: []string{"付款审批", "付款确认"},
			Stages: []defaultStageSpec{
				{Title: "业务审核", Description: "确认付款依据、履约进度与业务真实性", TimeoutMinutes: 1440, RejectTargetStage: 0},
				{Title: "财务复核", Description: "核对预算、票据、税务与账户信息", TimeoutMinutes: 1440, RejectTargetStage: 1},
				{Title: "出纳付款", Description: "执行付款并登记支付流水与付款时间", TimeoutMinutes: 720, RejectTargetStage: 2},
				{Title: "到账确认", Description: "确认收款到账并完成支付凭证归集", TimeoutMinutes: 1440, RejectTargetStage: 3},
			},
			Fields: []map[string]any{
				flowField("payee", "收款方", "text", true, nil),
				flowField("amount", "付款金额", "number", true, nil),
				flowField("plannedDate", "计划付款日", "date", true, nil),
				flowField("accountSuffix", "账户尾号", "text", true, nil),
				flowField("purpose", "付款用途", "textarea", true, nil),
			},
		},
	}
}

func flowField(key, label, fieldType string, required bool, extra map[string]any) map[string]any {
	field := map[string]any{"key": key, "label": label, "type": fieldType, "required": required, "defaultValue": "", "placeholder": ""}
	for key, value := range extra {
		field[key] = value
	}
	return field
}

func valueOptions(values ...string) []map[string]string {
	options := make([]map[string]string, 0, len(values)/2)
	for index := 0; index+1 < len(values); index += 2 {
		options = append(options, map[string]string{"label": values[index], "value": values[index+1]})
	}
	return options
}
