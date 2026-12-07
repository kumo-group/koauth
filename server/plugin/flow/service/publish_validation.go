package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	system "github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func (flowService *FlowService) validatePublishNodeConfiguration(ctx context.Context, graph model.Graph) error {
	var db *gorm.DB
	if global.KMA_DB != nil {
		db = global.KMA_DB.WithContext(ctx)
	}
	return flowService.validatePublishNodeConfigurationTx(ctx, db, graph)
}

func (flowService *FlowService) validatePublishNodeConfigurationTx(ctx context.Context, db *gorm.DB, graph model.Graph) error {
	runtimeConfig := RuntimeFlowConfig()
	for _, node := range graph.Nodes {
		switch node.Shape {
		case model.EVENT_NODE:
			assigneeCount, exact, err := flowService.validatePublishAssignees(ctx, db, node.Data.AssigneeMode, node.Data.AssigneeScope, node.Data.Assignee)
			if err != nil {
				return fmt.Errorf("节点[%s]办理人不可解析: %w", node.ID, err)
			}
			if err = validateApprovalPolicy(node, assigneeCount, exact); err != nil {
				return err
			}
			if err = validateRejectTargetConfiguration(graph, node); err != nil {
				return err
			}
			if err = validateApprovalDecisionRouting(graph, node); err != nil {
				return err
			}
			if ccScopeConfigured(parseAssigneeScope(node.Data.CCScope)) {
				if _, _, err = flowService.validatePublishAssignees(ctx, db, "", node.Data.CCScope, nil); err != nil {
					return fmt.Errorf("节点[%s]抄送人不可解析: %w", node.ID, err)
				}
			}
		case model.SCRIPT_NODE:
			if err := validateScriptNodeForPublish(node, runtimeConfig); err != nil {
				return fmt.Errorf("节点[%s]脚本安全配置无效: %w", node.ID, err)
			}
		case model.HTTP_NODE:
			if err := validateHTTPNodeForPublish(node, runtimeConfig); err != nil {
				return fmt.Errorf("节点[%s]HTTP安全配置无效: %w", node.ID, err)
			}
		}
	}
	return nil
}

// ccScopeConfigured 判断抄送来源是否真正配置了接收人。
// 设计器未配置抄送时会把默认值 {type:"user",ids:[]} 一并保存，
// 这类空用户来源等同于“不抄送”，发布校验不应要求它解析出用户。
func ccScopeConfigured(scope *model.AssigneeScope) bool {
	if scope == nil {
		return false
	}
	if scope.Type == "user" {
		return len(uniqueNonZeroUint(scope.IDs)) > 0
	}
	return true
}

func validateApprovalPolicy(node model.Node, assigneeCount int, exact bool) error {
	signMode := defaultString(node.Data.SignMode, "any")
	switch signMode {
	case "any", "all":
	case "ratio":
		if node.Data.RequiredCount <= 0 {
			return fmt.Errorf("节点[%s]比例会签通过票数必须大于 0", node.ID)
		}
		if exact && node.Data.RequiredCount > assigneeCount {
			return fmt.Errorf("节点[%s]比例会签通过票数 %d 超过可解析办理人数 %d", node.ID, node.Data.RequiredCount, assigneeCount)
		}
	default:
		return fmt.Errorf("节点[%s]签署模式[%s]无效", node.ID, signMode)
	}

	switch defaultString(node.Data.RejectMode, "any") {
	case "any", "impossible":
	default:
		return fmt.Errorf("节点[%s]拒绝判定无效", node.ID)
	}
	switch defaultString(node.Data.RejectPolicy, "to_prev") {
	case "terminate", "to_prev", "to_start", "to_node":
	default:
		return fmt.Errorf("节点[%s]驳回策略无效", node.ID)
	}
	if node.Data.TimeoutMinutes < 0 {
		return fmt.Errorf("节点[%s]任务超时分钟数不能小于 0", node.ID)
	}
	return nil
}

func validateRejectTargetConfiguration(graph model.Graph, node model.Node) error {
	if defaultString(node.Data.RejectPolicy, "to_prev") != "to_node" {
		return nil
	}
	targetID := strings.TrimSpace(node.Data.RejectTargetNodeID)
	if targetID == "" {
		return fmt.Errorf("节点[%s]驳回到指定节点时必须选择指定目标", node.ID)
	}
	nodeMap := make(map[string]model.Node, len(graph.Nodes))
	for _, item := range graph.Nodes {
		nodeMap[item.ID] = item
	}
	target, exists := nodeMap[targetID]
	if !exists {
		return fmt.Errorf("节点[%s]指定的驳回目标[%s]不存在", node.ID, targetID)
	}
	if target.Shape != model.EVENT_NODE {
		return fmt.Errorf("节点[%s]指定的驳回目标[%s]不是人工节点", node.ID, targetID)
	}
	if !graphNodeCanReach(graph, targetID, node.ID) {
		return fmt.Errorf("节点[%s]指定的驳回目标[%s]不是当前节点的上游人工节点", node.ID, targetID)
	}
	return nil
}

// validateApprovalDecisionRouting 校验“人工节点 → 决策节点”的审批走向配置。
//
// 决策节点一旦出现 approve 或 reject 分支，就按审批结果路由处理：必须同时具备
// 可通过的通过分支（approve 或默认分支）与 reject 分支，且驳回只能落到人工节点
// 或结束节点。只有表达式/默认分支的决策节点仍按普通条件分支处理，驳回继续使用
// 节点自身的 rejectPolicy。
func validateApprovalDecisionRouting(graph model.Graph, node model.Node) error {
	decisionNode, exists := approvalDecisionSuccessor(graph, node.ID)
	if !exists {
		return nil
	}

	hasApprove := false
	hasReject := false
	hasDefaultBranch := false
	rejectTargetID := ""
	for _, edge := range graph.Edges {
		if edge.Source == nil || edge.Source.Cell != decisionNode.ID {
			continue
		}
		logic := strings.TrimSpace(edge.Data.Logic)
		switch {
		case strings.EqualFold(logic, model.StepActionApprove):
			hasApprove = true
		case strings.EqualFold(logic, model.StepActionReject):
			hasReject = true
			if edge.Target != nil {
				rejectTargetID = edge.Target.Cell
			}
		case logic == "" && strings.TrimSpace(edge.Data.Expression) == "":
			hasDefaultBranch = true
		}
	}

	if !hasApprove && !hasReject {
		return nil
	}
	if !hasReject {
		return fmt.Errorf("节点[%s]后的决策节点[%s]缺少驳回分支，请把驳回连线的分支逻辑值设为 reject", node.ID, decisionNode.ID)
	}
	if !hasApprove && !hasDefaultBranch {
		return fmt.Errorf("节点[%s]后的决策节点[%s]缺少通过分支，请配置逻辑值 approve 或保留一条默认分支", node.ID, decisionNode.ID)
	}

	target, targetExists := flowNodeByID(graph, rejectTargetID)
	if !targetExists {
		return fmt.Errorf("节点[%s]后的决策节点[%s]驳回分支目标节点[%s]不存在", node.ID, decisionNode.ID, rejectTargetID)
	}
	if target.Shape != model.EVENT_NODE && !model.IsEndNodeShape(target.Shape) {
		return fmt.Errorf("节点[%s]后的决策节点[%s]驳回分支只能指向人工节点或结束节点", node.ID, decisionNode.ID)
	}
	if target.ID == node.ID {
		return fmt.Errorf("节点[%s]后的决策节点[%s]驳回分支不能指回当前节点", node.ID, decisionNode.ID)
	}
	return nil
}

// approvalDecisionSuccessor 返回人工节点唯一后继上的决策节点。
func approvalDecisionSuccessor(graph model.Graph, nodeID string) (model.Node, bool) {
	targetID := ""
	count := 0
	for _, edge := range graph.Edges {
		if edge.Source == nil || edge.Source.Cell != nodeID || edge.Target == nil {
			continue
		}
		count++
		targetID = edge.Target.Cell
	}
	if count != 1 {
		return model.Node{}, false
	}
	target, exists := flowNodeByID(graph, targetID)
	if !exists || target.Shape != model.DECISION_NODE {
		return model.Node{}, false
	}
	return target, true
}

func flowNodeByID(graph model.Graph, nodeID string) (model.Node, bool) {
	for _, item := range graph.Nodes {
		if item.ID == nodeID {
			return item, true
		}
	}
	return model.Node{}, false
}

func graphNodeCanReach(graph model.Graph, sourceID, targetID string) bool {
	if sourceID == "" || targetID == "" || sourceID == targetID {
		return false
	}
	outgoing := make(map[string][]string, len(graph.Nodes))
	for _, edge := range graph.Edges {
		if edge.Source == nil || edge.Target == nil || edge.Source.Cell == "" || edge.Target.Cell == "" {
			continue
		}
		outgoing[edge.Source.Cell] = append(outgoing[edge.Source.Cell], edge.Target.Cell)
	}
	queue := append([]string(nil), outgoing[sourceID]...)
	visited := map[string]struct{}{sourceID: {}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current == targetID {
			return true
		}
		if _, seen := visited[current]; seen {
			continue
		}
		visited[current] = struct{}{}
		queue = append(queue, outgoing[current]...)
	}
	return false
}

func (flowService *FlowService) validatePublishAssignees(
	ctx context.Context,
	db *gorm.DB,
	mode string,
	scopeRaw datatypes.JSON,
	legacy datatypes.JSON,
) (count int, exact bool, err error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "initiator" {
		return 1, true, nil
	}
	scope := parseAssigneeScope(scopeRaw)
	if scope == nil {
		ids := uniqueNonZeroUint(parseUintSlice(legacy))
		if len(ids) > 0 {
			if db == nil {
				return 0, true, errors.New("数据库未初始化")
			}
			return validateStaticPublishAssignees(db.WithContext(ctx), ids)
		}
		if mode == "start" {
			return 1, true, nil
		}
		return 0, true, errors.New("未配置办理人来源")
	}
	if mode == "start" && scope.Type == "user" && len(uniqueNonZeroUint(scope.IDs)) == 0 {
		return 1, true, nil
	}

	switch scope.Type {
	case "initiator":
		return 1, true, nil
	case "starterDept", "starterDeptLeader", "starterDeptLeaderRecursive":
		return 0, false, nil
	case "user":
		if db == nil {
			return 0, true, errors.New("数据库未初始化")
		}
		return validateStaticPublishAssignees(db, scope.IDs)
	case "department":
		if db == nil {
			return 0, true, errors.New("数据库未初始化")
		}
		var ids []uint
		err = db.WithContext(ctx).Model(new(system.SysUserDepartment)).
			Where("sys_department_id IN ?", uniqueNonZeroUint(scope.IDs)).
			Distinct("sys_user_id").Pluck("sys_user_id", &ids).Error
		if err != nil {
			return 0, true, err
		}
		return validateStaticPublishAssignees(db, ids)
	case "position":
		if db == nil {
			return 0, true, errors.New("数据库未初始化")
		}
		var ids []uint
		err = db.WithContext(ctx).Model(new(system.SysUserPosition)).
			Where("sys_position_id IN ?", uniqueNonZeroUint(scope.IDs)).
			Distinct("sys_user_id").Pluck("sys_user_id", &ids).Error
		if err != nil {
			return 0, true, err
		}
		return validateStaticPublishAssignees(db, ids)
	case "role":
		if db == nil {
			return 0, true, errors.New("数据库未初始化")
		}
		roleIDs := uniqueNonZeroUint(scope.IDs)
		if len(roleIDs) == 0 {
			return 0, true, errors.New("未配置角色")
		}
		var viaAuthority []uint
		if err = db.WithContext(ctx).Model(new(system.SysUserAuthority)).
			Where("sys_authority_authority_id IN ?", roleIDs).
			Distinct("sys_user_id").Pluck("sys_user_id", &viaAuthority).Error; err != nil {
			return 0, true, err
		}
		var viaMain []uint
		if err = db.WithContext(ctx).Model(new(system.SysUser)).
			Where("authority_id IN ?", roleIDs).Pluck("id", &viaMain).Error; err != nil {
			return 0, true, err
		}
		return validateStaticPublishAssignees(db, append(viaAuthority, viaMain...))
	case "deptLeader":
		if db == nil {
			return 0, true, errors.New("数据库未初始化")
		}
		deptIDs := uniqueNonZeroUint(scope.IDs)
		if len(deptIDs) == 0 {
			return 0, true, errors.New("未配置部门")
		}
		var ids []uint
		if err = db.WithContext(ctx).Model(new(system.SysDepartment)).
			Where("id IN ? AND leader_id > 0", deptIDs).
			Distinct("leader_id").Pluck("leader_id", &ids).Error; err != nil {
			return 0, true, err
		}
		return validateStaticPublishAssignees(db, ids)
	default:
		return 0, true, fmt.Errorf("未知办理人来源[%s]", scope.Type)
	}
}

func validateStaticPublishAssignees(db *gorm.DB, ids []uint) (int, bool, error) {
	ids = uniqueNonZeroUint(ids)
	if len(ids) == 0 {
		return 0, true, errors.New("未解析到可用用户")
	}
	if err := validateEnabledTaskUsers(db, ids); err != nil {
		return 0, true, err
	}
	return len(ids), true, nil
}

func validateScriptNodeForPublish(node model.Node, runtimeConfig model.FlowConfig) error {
	if !runtimeConfig.ScriptNodeEnabled {
		return errors.New("脚本节点未启用")
	}
	cfg, err := parseScriptNodeConfig(node.Data.ScriptConfig)
	if err != nil {
		return err
	}
	if _, err = allowedScriptRunner(cfg.Runner, runtimeConfig.ScriptRunnerWhitelist); err != nil {
		return err
	}
	if _, configured := cfg.Extra["timeoutMs"]; configured && cfg.TimeoutMS > runtimeConfig.ScriptTimeout*1000 {
		return fmt.Errorf("节点超时 %dms 超过运行上限 %ds", cfg.TimeoutMS, runtimeConfig.ScriptTimeout)
	}
	return nil
}

func validateHTTPNodeForPublish(node model.Node, runtimeConfig model.FlowConfig) error {
	cfg, err := parseHTTPNodeConfig(node.Data.HTTPConfig)
	if err != nil {
		return err
	}
	if _, configured := cfg.Extra["timeoutMs"]; configured && cfg.TimeoutMS > runtimeConfig.HTTPNodeTimeout*1000 {
		return fmt.Errorf("节点超时 %dms 超过运行上限 %ds", cfg.TimeoutMS, runtimeConfig.HTTPNodeTimeout)
	}
	var whitelist []string
	if err = json.Unmarshal(runtimeConfig.HTTPHostWhitelist, &whitelist); err != nil || len(whitelist) == 0 {
		return errors.New("HTTP Host 白名单为空")
	}
	if strings.Contains(cfg.URL, "{{") {
		return errors.New("HTTP 节点 URL 的协议和 Host 不允许使用模板变量")
	}
	parsed, err := url.Parse(cfg.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return errors.New("HTTP 节点 URL 必须是完整的 http 或 https 地址")
	}
	if !flowHostAllowed(parsed.Hostname(), whitelist) {
		return fmt.Errorf("HTTP 节点 Host[%s]不在白名单内", parsed.Hostname())
	}
	if runtimeConfig.HTTPDenyPrivateNetwork {
		if ip := net.ParseIP(parsed.Hostname()); ip != nil && isPrivateFlowAddress(ip) {
			return fmt.Errorf("HTTP 节点 Host[%s]是禁止访问的地址", parsed.Hostname())
		}
	}
	return nil
}

func isPrivateFlowAddress(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified() || ip.Equal(net.ParseIP("169.254.169.254"))
}
