package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

type FlowService struct {
}

func findFlowByID(db *gorm.DB, id string) (flow model.Flow, exists bool, err error) {
	query := db.Model(new(model.Flow)).Where("id = ?", id)
	var count int64
	if err = query.Count(&count).Error; err != nil || count == 0 {
		return flow, false, err
	}
	result := query.Limit(1).Find(&flow)
	if result.Error != nil {
		return flow, false, result.Error
	}
	return flow, result.RowsAffected > 0, nil
}

// CreateFlow 创建流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) CreateFlow(ctx context.Context, flow *model.Flow) (err error) {
	if flow == nil {
		return errors.New("流程不能为空")
	}
	if flow.UUID == uuid.Nil {
		flow.UUID = uuid.New()
	}
	flow.Name = strings.TrimSpace(flow.Name)
	flow.Code = strings.TrimSpace(flow.Code)
	if flow.Name == "" {
		return errors.New("流程名称不能为空")
	}
	if flow.Code == "" {
		flow.Code = "flow." + flow.UUID.String()
	}
	identity, hasIdentity := datascope.FromContext(ctx)
	var creatorGrant *model.FlowGrant
	if hasIdentity && !identity.IsSystem && identity.AuthorityID != 0 {
		grant := model.FlowGrant{
			FlowUUID: flow.UUID, AuthorityID: identity.AuthorityID,
			CanStart: true, CanView: true, CanEdit: true, CanManage: true,
		}
		if err := validateGrantAuthorities(ctx, []model.FlowGrant{grant}); err != nil {
			return err
		}
		creatorGrant = &grant
	}
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(flow).Error; err != nil {
			return err
		}
		if creatorGrant == nil {
			return nil
		}
		return tx.Create(creatorGrant).Error
	})
}

// DeleteFlow 删除流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) DeleteFlow(ctx context.Context, ID string) (err error) {
	flow, exists, err := findFlowByID(global.KMA_DB.WithContext(ctx), ID)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("流程不存在")
	}
	if err = requireFlowPermission(ctx, flow.UUID, PermissionManage); err != nil {
		return err
	}
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var versionCount int64
		if err := tx.Model(new(model.FlowVersion)).Where("flow_uuid = ?", flow.UUID).Count(&versionCount).Error; err != nil {
			return err
		}
		var workCount int64
		if err := tx.Model(new(model.TransitionExample)).Where("flow_uuid = ?", flow.UUID).Count(&workCount).Error; err != nil {
			return err
		}
		if versionCount > 0 || workCount > 0 {
			return errors.New("流程已有版本或实例引用，只能停用，不能删除")
		}
		if err := tx.Unscoped().Where("flow_uuid = ?", flow.UUID).Delete(new(model.FlowGrant)).Error; err != nil {
			return err
		}
		return tx.Delete(new(model.Flow), "id = ?", flow.ID).Error
	})
}

// DeleteFlowByIds 批量删除流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) DeleteFlowByIds(ctx context.Context, IDs []string) (err error) {
	for _, id := range IDs {
		if err = flowService.DeleteFlow(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// UpdateFlow 更新流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) UpdateFlow(ctx context.Context, flow model.Flow) (err error) {
	existing, exists, err := findFlowByID(global.KMA_DB.WithContext(ctx), fmt.Sprint(flow.ID))
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("流程不存在")
	}
	if err = requireFlowPermission(ctx, existing.UUID, PermissionEdit); err != nil {
		return err
	}
	return global.KMA_DB.WithContext(ctx).Model(new(model.Flow)).Where("id = ?", existing.ID).Updates(map[string]any{
		"name":     strings.TrimSpace(flow.Name),
		"code":     strings.TrimSpace(flow.Code),
		"category": strings.TrimSpace(flow.Category),
		"desc":     flow.Desc,
	}).Error
}

// GetFlow 根据ID获取流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) GetFlow(ctx context.Context, ID string, uuid string) (flow model.Flow, err error) {
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	var exists bool
	if strings.TrimSpace(ID) != "" {
		flow, exists, err = findFlowByID(db, ID)
	} else if strings.TrimSpace(uuid) != "" {
		flowUUID, parseErr := uuidpkgParse(uuid)
		if parseErr != nil {
			return flow, errors.New("流程 UUID 格式不正确")
		}
		flow, exists, err = findFlowByUUID(db, flowUUID)
	} else {
		return flow, errors.New("流程 ID 或 UUID 不能为空")
	}
	if err != nil {
		return flow, err
	}
	if !exists {
		return flow, errors.New("流程不存在")
	}
	if err = requireFlowPermission(ctx, flow.UUID, PermissionView); err != nil {
		return model.Flow{}, err
	}
	return flow, nil
}

func (flowService *FlowService) GetFlowDefinitionDetail(ctx context.Context, ID string, uuid string) (model.FlowDefinitionDetail, error) {
	flow, err := flowService.GetFlow(ctx, ID, uuid)
	if err != nil {
		return model.FlowDefinitionDetail{}, err
	}
	permissions, err := (&GrantService{}).GetPermissions(ctx, flow.UUID)
	if err != nil {
		return model.FlowDefinitionDetail{}, err
	}
	return model.FlowDefinitionDetail{Reflow: flow, Permissions: permissions}, nil
}

func (flowService *FlowService) FindGraph(ctx context.Context, uuid string) (graph model.Graph, err error) {
	flowUUID, err := uuidpkgParse(uuid)
	if err != nil {
		return graph, errors.New("流程 UUID 格式不正确")
	}
	if err = requireFlowPermission(ctx, flowUUID, PermissionView); err != nil {
		return graph, err
	}
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).Model(new(model.Graph)).Where("flow_uuid = ?", uuid)
	var count int64
	if err = db.Count(&count).Error; err != nil || count == 0 {
		return graph, err
	}
	err = db.Preload("Nodes").
		Preload("Nodes.Data").
		Preload("Edges").
		Preload("Edges.Data").
		Preload("Edges.Source").
		Preload("Edges.Target").
		Limit(1).Find(&graph).Error
	return graph, err
}

func (flowService *FlowService) SaveGraph(ctx context.Context, graph model.Graph) (err error) {
	if err = flowService.validateGraph(graph); err != nil {
		return err
	}
	flowUUID, err := uuid.Parse(graph.FlowUUID)
	if err != nil {
		return errors.New("流程UUID格式不正确")
	}
	if err = requireFlowPermission(ctx, flowUUID, PermissionEdit); err != nil {
		return err
	}
	if err = flowService.validateFormReferences(ctx, graph); err != nil {
		return err
	}
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var g model.Graph
		graphQuery := tx.Model(new(model.Graph)).Where("flow_uuid = ?", graph.FlowUUID)
		var graphCount int64
		if countErr := graphQuery.Count(&graphCount).Error; countErr != nil {
			return countErr
		}
		if graphCount == 0 {
			if createErr := tx.Unscoped().Session(&gorm.Session{NewDB: true}).Create(&graph).Error; createErr != nil {
				return createErr
			}
			return (&VersionService{}).saveDraftSnapshotTx(tx, flowUUID, graph)
		}
		if findErr := tx.Preload("Nodes").
			Preload("Nodes.Data").
			Preload("Edges").
			Preload("Edges.Data").
			Preload("Edges.Source").
			Preload("Edges.Target").Limit(1).Find(&g, "flow_uuid = ?", graph.FlowUUID).Error; findErr != nil {
			return findErr
		}
		tx = tx.Unscoped().Session(&gorm.Session{NewDB: true})
		txErr := tx.Delete(&g).Error
		if txErr != nil {
			return txErr
		}

		var NodeIds []string
		for _, node := range g.Nodes {
			NodeIds = append(NodeIds, node.ID)
		}
		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.Node{}, "id in ?", NodeIds).Error
		if txErr != nil {
			return txErr
		}

		var EdgeIds []string
		var SourceIDS []string
		var TargetIDS []string
		for _, edge := range g.Edges {
			EdgeIds = append(EdgeIds, edge.ID)
			if edge.Source != nil {
				SourceIDS = append(SourceIDS, edge.Source.EdgeID)
			}
			if edge.Target != nil {
				TargetIDS = append(TargetIDS, edge.Target.EdgeID)
			}
		}

		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.Edge{}, "graph_id = ?", g.ID).Error
		if txErr != nil {
			return txErr
		}

		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.Source{}, "edge_id in ?", SourceIDS).Error
		if txErr != nil {
			return txErr
		}

		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.Target{}, "edge_id in ?", TargetIDS).Error
		if txErr != nil {
			return txErr
		}

		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.EdgeData{}, "edge_id in ?", EdgeIds).Error
		if txErr != nil {
			return txErr
		}

		tx = tx.Session(&gorm.Session{NewDB: true})
		txErr = tx.Delete(&[]model.NodeData{}, "node_id in ?", NodeIds).Error
		if txErr != nil {
			return txErr
		}

		if txErr = tx.Create(&graph).Error; txErr != nil {
			return txErr
		}
		return (&VersionService{}).saveDraftSnapshotTx(tx, flowUUID, graph)
	})
}

func (flowService *FlowService) validateGraph(graph model.Graph) error {
	if strings.TrimSpace(graph.FlowUUID) == "" {
		return errors.New("流程UUID不能为空")
	}
	if len(graph.Nodes) == 0 {
		return errors.New("流程图至少需要一个节点")
	}
	runtimeConfig := RuntimeFlowConfig()
	if len(graph.Nodes) > runtimeConfig.MaxNodesPerGraph {
		return fmt.Errorf("流程图节点数量 %d 超过节点上限 %d", len(graph.Nodes), runtimeConfig.MaxNodesPerGraph)
	}

	nodeMap := map[string]model.Node{}
	knownShapes := map[string]struct{}{
		model.START_NODE:       {},
		model.END_NODE:         {},
		model.END_SUCCESS_NODE: {},
		model.END_FAIL_NODE:    {},
		model.EVENT_NODE:       {},
		model.HTTP_NODE:        {},
		model.SCRIPT_NODE:      {},
		model.DECISION_NODE:    {},
		model.PARALLEL_NODE:    {},
		model.MERGE_NODE:       {},
	}
	startCount := 0
	endCount := 0
	for _, node := range graph.Nodes {
		nodeID := strings.TrimSpace(node.ID)
		if nodeID == "" {
			return errors.New("存在空节点ID")
		}
		if _, ok := nodeMap[nodeID]; ok {
			return fmt.Errorf("节点ID重复[%s]", nodeID)
		}
		if _, ok := knownShapes[node.Shape]; !ok {
			return fmt.Errorf("node[%s] has unsupported shape[%s]", nodeID, node.Shape)
		}
		nodeMap[nodeID] = node
		if node.Shape == model.START_NODE {
			startCount++
		}
		if model.IsEndNodeShape(node.Shape) {
			endCount++
		}
	}
	if startCount == 0 {
		return errors.New("流程图缺少开始节点")
	}
	if startCount > 1 {
		return errors.New("流程图存在多个开始节点")
	}
	if endCount == 0 {
		return errors.New("流程图至少需要一个结束节点")
	}

	outgoing := map[string][]model.Edge{}
	incoming := map[string][]model.Edge{}
	edgeIDSet := map[string]struct{}{}
	for _, edge := range graph.Edges {
		edgeID := strings.TrimSpace(edge.ID)
		if edgeID == "" {
			return errors.New("存在空连线ID")
		}
		if _, ok := edgeIDSet[edgeID]; ok {
			return fmt.Errorf("连线ID重复[%s]", edgeID)
		}
		edgeIDSet[edgeID] = struct{}{}

		if edge.Source == nil || edge.Target == nil {
			return fmt.Errorf("连线[%s]缺少起点或终点", edgeID)
		}
		sourceID := strings.TrimSpace(edge.Source.Cell)
		targetID := strings.TrimSpace(edge.Target.Cell)
		if sourceID == "" || targetID == "" {
			return fmt.Errorf("连线[%s]的起点或终点为空", edgeID)
		}
		if _, ok := nodeMap[sourceID]; !ok {
			return fmt.Errorf("连线[%s]引用了不存在的起点[%s]", edgeID, sourceID)
		}
		if _, ok := nodeMap[targetID]; !ok {
			return fmt.Errorf("连线[%s]引用了不存在的终点[%s]", edgeID, targetID)
		}
		if sourceID == targetID {
			return fmt.Errorf("连线[%s]不能连接节点自身[%s]", edgeID, sourceID)
		}
		outgoing[sourceID] = append(outgoing[sourceID], edge)
		incoming[targetID] = append(incoming[targetID], edge)
	}

	startNodeID := ""
	for nodeID, node := range nodeMap {
		if node.Shape == model.START_NODE {
			startNodeID = nodeID
			if len(incoming[nodeID]) > 0 {
				return fmt.Errorf("开始节点[%s]不能有入口", nodeID)
			}
			break
		}
	}

	reachable := map[string]struct{}{startNodeID: {}}
	queue := []string{startNodeID}
	for len(queue) > 0 {
		nodeID := queue[0]
		queue = queue[1:]
		for _, edge := range outgoing[nodeID] {
			targetID := edge.Target.Cell
			if _, seen := reachable[targetID]; seen {
				continue
			}
			reachable[targetID] = struct{}{}
			queue = append(queue, targetID)
		}
	}
	for nodeID := range nodeMap {
		if _, ok := reachable[nodeID]; !ok {
			return fmt.Errorf("节点[%s]从开始节点不可达", nodeID)
		}
	}

	canReachEnd := map[string]struct{}{}
	reverseQueue := make([]string, 0, endCount)
	for nodeID, node := range nodeMap {
		if model.IsEndNodeShape(node.Shape) {
			canReachEnd[nodeID] = struct{}{}
			reverseQueue = append(reverseQueue, nodeID)
		}
	}
	for len(reverseQueue) > 0 {
		nodeID := reverseQueue[0]
		reverseQueue = reverseQueue[1:]
		for _, edge := range incoming[nodeID] {
			if _, seen := canReachEnd[edge.Source.Cell]; seen {
				continue
			}
			canReachEnd[edge.Source.Cell] = struct{}{}
			reverseQueue = append(reverseQueue, edge.Source.Cell)
		}
	}
	for nodeID := range nodeMap {
		if _, ok := canReachEnd[nodeID]; !ok {
			return fmt.Errorf("节点[%s]无法到达结束节点", nodeID)
		}
	}

	for nodeID, node := range nodeMap {
		edges := outgoing[nodeID]
		switch node.Shape {
		case model.END_NODE, model.END_SUCCESS_NODE, model.END_FAIL_NODE:
			if len(edges) > 0 {
				return fmt.Errorf("结束节点[%s]不能有出口", nodeID)
			}
			if len(incoming[nodeID]) == 0 {
				return fmt.Errorf("结束节点[%s]至少需要一个入口", nodeID)
			}
		case model.DECISION_NODE:
			if len(edges) == 0 {
				return fmt.Errorf("决策节点[%s]至少需要一个出口", nodeID)
			}
			logicSet := map[string]struct{}{}
			expressionSet := map[string]struct{}{}
			defaultCount := 0
			logicCount := 0
			expressionCount := 0
			for _, edge := range edges {
				logic := strings.TrimSpace(edge.Data.Logic)
				expression := strings.TrimSpace(edge.Data.Expression)
				if logic != "" && expression != "" {
					return fmt.Errorf("决策节点[%s]的分支不能同时配置逻辑值和条件表达式", nodeID)
				}

				if logic == "" && expression == "" {
					defaultCount++
					continue
				}

				if logic != "" {
					logicCount++
					if _, ok := logicSet[logic]; ok {
						return fmt.Errorf("决策节点[%s]存在重复逻辑值[%s]", nodeID, logic)
					}
					logicSet[logic] = struct{}{}
				}
				if expression != "" {
					expressionCount++
					if err := validateConditionExpression(expression); err != nil {
						return fmt.Errorf("决策节点[%s]分支表达式[%s]不合法: %w", nodeID, expression, err)
					}
					if _, ok := expressionSet[expression]; ok {
						return fmt.Errorf("决策节点[%s]存在重复条件表达式[%s]", nodeID, expression)
					}
					expressionSet[expression] = struct{}{}
				}
			}
			if logicCount > 0 && expressionCount > 0 {
				return fmt.Errorf("决策节点[%s]不能混用逻辑值分支和条件表达式分支", nodeID)
			}
			if len(edges) > 1 && defaultCount > 1 {
				return fmt.Errorf("决策节点[%s]最多只能有一个默认分支(逻辑值和表达式都为空)", nodeID)
			}
			if len(edges) > 1 && defaultCount == len(edges) {
				return fmt.Errorf("决策节点[%s]存在多个出口时，至少一个分支需要配置逻辑值或条件表达式", nodeID)
			}
		case model.PARALLEL_NODE:
			if len(edges) < 2 {
				return fmt.Errorf("并行节点[%s]至少需要两个出口", nodeID)
			}
			if len(edges) > runtimeConfig.MaxParallelBranches {
				return fmt.Errorf("并行节点[%s]分支数量 %d 超过并行分支上限 %d", nodeID, len(edges), runtimeConfig.MaxParallelBranches)
			}
		case model.MERGE_NODE:
			if len(incoming[nodeID]) < 2 {
				return fmt.Errorf("合并节点[%s]至少需要两个入口", nodeID)
			}
			if len(edges) != 1 {
				return fmt.Errorf("合并节点[%s]仅允许一个出口", nodeID)
			}
		default:
			if len(edges) == 0 {
				return fmt.Errorf("节点[%s]至少需要一个出口", nodeID)
			}
			if len(edges) > 1 {
				return fmt.Errorf("节点[%s]存在多个出口，请改用决策节点或并行节点", nodeID)
			}
		}
	}

	return nil
}

// GetFlowInfoList 分页获取流程管理记录
// Author [piexlmax](https://github.com/piexlmax)
func (flowService *FlowService) GetFlowInfoList(ctx context.Context, info model.FlowSearch) (list []model.FlowDefinitionListItem, total int64, err error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok {
		return nil, 0, errors.New("查询流程定义需要数据权限身份")
	}
	limit, offset := info.LimitOffset()
	db := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).Model(new(model.Flow))
	if !identity.IsSystem && identity.AuthorityID != 888 {
		db = db.Joins(
			"JOIN kma_flow_grants AS access_grant ON access_grant.flow_uuid = kma_flow.uuid AND access_grant.deleted_at IS NULL",
		).Where(
			"access_grant.authority_id = ? AND (access_grant.can_view = ? OR access_grant.can_edit = ? OR access_grant.can_manage = ?)",
			identity.AuthorityID, true, true, true,
		)
	}
	var flows []model.Flow
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("kma_flow.created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	if info.StartUpdatedAt != nil {
		db = db.Where("kma_flow.updated_at >= ?", info.StartUpdatedAt)
	}
	if info.EndUpdatedAt != nil {
		db = db.Where("kma_flow.updated_at < ?", info.EndUpdatedAt)
	}
	if name := strings.TrimSpace(info.Name); name != "" {
		db = db.Where("kma_flow.name LIKE ?", "%"+name+"%")
	}
	if flowUUID := strings.TrimSpace(info.UUID); flowUUID != "" {
		db = db.Where("kma_flow.uuid = ?", flowUUID)
	}
	switch status := strings.TrimSpace(info.PublishStatus); status {
	case "":
	case "published":
		db = db.Where("v_flow.current_version_id > 0")
	case "unpublished":
		db = db.Where("kma_flow.current_version_id = 0")
	default:
		return nil, 0, errors.New("发布状态必须为 published 或 unpublished")
	}
	if info.Enabled != nil {
		db = db.Where("kma_flow.enabled = ?", *info.Enabled)
	}
	if info.AuthorityID > 0 {
		db = db.Where(`EXISTS (
			SELECT 1 FROM kma_flow_grants AS filter_grant
			WHERE filter_grant.flow_uuid = kma_flow.uuid
				AND filter_grant.authority_id = ?
				AND filter_grant.deleted_at IS NULL
		)`, info.AuthorityID)
	}
	err = db.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}
	if err = db.Order("kma_flow.updated_at DESC, kma_flow.id DESC").Find(&flows).Error; err != nil {
		return nil, 0, err
	}
	list, err = hydrateFlowDefinitionList(ctx, identity, flows)
	return list, total, err
}

func uuidpkgParse(value string) (uuid.UUID, error) {
	return uuid.Parse(strings.TrimSpace(value))
}

func hydrateFlowDefinitionList(
	ctx context.Context,
	identity *datascope.Identity,
	flows []model.Flow,
) ([]model.FlowDefinitionListItem, error) {
	if len(flows) == 0 {
		return []model.FlowDefinitionListItem{}, nil
	}
	flowUUIDs := make([]uuid.UUID, 0, len(flows))
	for _, flow := range flows {
		flowUUIDs = append(flowUUIDs, flow.UUID)
	}
	systemDB := global.KMA_DB.WithContext(datascope.WithSystem(ctx))
	type activeWorkCount struct {
		FlowUUID uuid.UUID
		Count    int64
	}
	var activeCounts []activeWorkCount
	if err := systemDB.Model(new(model.TransitionExample)).
		Select("flow_uuid, COUNT(*) AS count").
		Where("flow_uuid IN ? AND status = ?", flowUUIDs, model.WorkStatusRunning).
		Group("flow_uuid").Find(&activeCounts).Error; err != nil {
		return nil, err
	}
	activeByFlow := make(map[uuid.UUID]int64, len(activeCounts))
	for _, count := range activeCounts {
		activeByFlow[count.FlowUUID] = count.Count
	}

	permissionByFlow := make(map[uuid.UUID]model.FlowDefinitionPermissions, len(flows))
	if identity.IsSystem || identity.AuthorityID == 888 {
		for _, flow := range flows {
			permissionByFlow[flow.UUID] = model.FlowDefinitionPermissions{
				CanStart: true, CanView: true, CanEdit: true, CanManage: true,
			}
		}
	} else {
		var grants []model.FlowGrant
		if err := systemDB.Where("flow_uuid IN ? AND authority_id = ?", flowUUIDs, identity.AuthorityID).
			Find(&grants).Error; err != nil {
			return nil, err
		}
		for _, grant := range grants {
			permissions := model.FlowDefinitionPermissions{
				CanStart:  grant.CanStart,
				CanView:   grant.CanView,
				CanEdit:   grant.CanEdit,
				CanManage: grant.CanManage,
			}
			if permissions.CanManage {
				permissions.CanStart = true
				permissions.CanView = true
				permissions.CanEdit = true
			} else if permissions.CanEdit {
				permissions.CanView = true
			}
			permissionByFlow[grant.FlowUUID] = permissions
		}
	}

	result := make([]model.FlowDefinitionListItem, 0, len(flows))
	for _, flow := range flows {
		errorCount, warningCount, err := flowDefinitionCheckupCounts(ctx, systemDB, flow)
		if err != nil {
			return nil, err
		}
		result = append(result, model.FlowDefinitionListItem{
			Flow:                flow,
			ActiveWorkCount:     activeByFlow[flow.UUID],
			CheckupErrorCount:   errorCount,
			CheckupWarningCount: warningCount,
			Permissions:         permissionByFlow[flow.UUID],
		})
	}
	return result, nil
}

func flowDefinitionCheckupCounts(ctx context.Context, db *gorm.DB, flow model.Flow) (int64, int64, error) {
	if flow.DraftVersionID == 0 {
		return 1, 0, nil
	}
	version, exists, err := findFlowVersionByID(db, flow.DraftVersionID)
	if err != nil {
		return 0, 0, err
	}
	if !exists {
		return 1, 0, nil
	}
	graph, err := graphFromSnapshot(version.GraphSnapshot)
	if err != nil {
		return 1, 0, nil
	}
	issues := analyzeGraphIssues(flow, graph)
	if err = (&FlowService{}).validateFormReferences(datascope.WithSystem(ctx), graph); err != nil {
		issues = append(issues, graphCheckupIssue(flow, checkupLevelError, "invalid_form_reference", "", err.Error()))
	}
	var errorsCount, warningsCount int64
	for _, issue := range issues {
		if issue.Level == checkupLevelError {
			errorsCount++
		} else if issue.Level == checkupLevelWarning {
			warningsCount++
		}
	}
	return errorsCount, warningsCount, nil
}
