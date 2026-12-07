package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"gorm.io/datatypes"
)

// expandAssigneeScope 把办理人来源配置展开为用户 ID 列表（去重排序）。
//
// 查询均直接走 sys_* 连接表/主表（数据权限引擎自动跳过 sys_ 前缀表，可拿到完整候选集），
// 不依赖本体 service 包，避免插件与本体 service 形成循环引用。
// 返回 (ids, err)：解析为空时返回 error，由上层 activateNode 决定阻断。
func (flowService *FlowService) expandAssigneeScope(ctx context.Context, scope model.AssigneeScope, starter uint) ([]uint, error) {
	switch scope.Type {
	case "user":
		return uniqueUint(scope.IDs), nil

	case "department":
		if len(scope.IDs) == 0 {
			return nil, errors.New("按部门办理人未配置部门")
		}
		var ids []uint
		err := global.KMA_DB.WithContext(ctx).
			Model(&system.SysUserDepartment{}).
			Where("sys_department_id IN ?", scope.IDs).
			Distinct("sys_user_id").
			Pluck("sys_user_id", &ids).Error
		if err != nil {
			return nil, fmt.Errorf("查询部门办理人失败: %w", err)
		}
		if len(ids) == 0 {
			return nil, fmt.Errorf("所选部门下没有可办理用户(部门ID: %v)", scope.IDs)
		}
		return uniqueUint(ids), nil

	case "position":
		if len(scope.IDs) == 0 {
			return nil, errors.New("按岗位办理人未配置岗位")
		}
		var ids []uint
		err := global.KMA_DB.WithContext(ctx).
			Model(&system.SysUserPosition{}).
			Where("sys_position_id IN ?", scope.IDs).
			Distinct("sys_user_id").
			Pluck("sys_user_id", &ids).Error
		if err != nil {
			return nil, fmt.Errorf("查询岗位办理人失败: %w", err)
		}
		if len(ids) == 0 {
			return nil, fmt.Errorf("所选岗位下没有可办理用户(岗位ID: %v)", scope.IDs)
		}
		return uniqueUint(ids), nil

	case "role":
		if len(scope.IDs) == 0 {
			return nil, errors.New("按角色办理人未配置角色")
		}
		// 多角色关联表
		var viaAuthority []uint
		_ = global.KMA_DB.WithContext(ctx).
			Model(&system.SysUserAuthority{}).
			Where("sys_authority_authority_id IN ?", scope.IDs).
			Distinct("sys_user_id").
			Pluck("sys_user_id", &viaAuthority).Error
		// 主角色 sys_users.authority_id
		var viaMain []uint
		_ = global.KMA_DB.WithContext(ctx).
			Model(&system.SysUser{}).
			Where("authority_id IN ?", scope.IDs).
			Pluck("id", &viaMain).Error
		merged := append(append([]uint{}, viaAuthority...), viaMain...)
		if len(merged) == 0 {
			return nil, fmt.Errorf("所选角色下没有可办理用户(角色ID: %v)", scope.IDs)
		}
		return uniqueUint(merged), nil

	case "deptLeader":
		if len(scope.IDs) == 0 {
			return nil, errors.New("部门负责人办理人未配置部门")
		}
		var ids []uint
		err := global.KMA_DB.WithContext(ctx).
			Model(&system.SysDepartment{}).
			Where("id IN ?", scope.IDs).
			Where("leader_id > 0").
			Distinct("leader_id").
			Pluck("leader_id", &ids).Error
		if err != nil {
			return nil, fmt.Errorf("查询部门负责人失败: %w", err)
		}
		if len(ids) == 0 {
			return nil, fmt.Errorf("所选部门未配置负责人(部门ID: %v)", scope.IDs)
		}
		return uniqueUint(ids), nil

	case "initiator":
		if starter == 0 {
			return nil, errors.New("发起人办理模式缺少发起人")
		}
		return []uint{starter}, nil

	case "starterDept":
		deptID, err := flowService.starterDeptID(ctx, starter)
		if err != nil {
			return nil, err
		}
		var ids []uint
		if qErr := global.KMA_DB.WithContext(ctx).
			Model(&system.SysUserDepartment{}).
			Where("sys_department_id = ?", deptID).
			Distinct("sys_user_id").
			Pluck("sys_user_id", &ids).Error; qErr != nil {
			return nil, fmt.Errorf("查询发起人同部门用户失败: %w", qErr)
		}
		if len(ids) == 0 {
			return nil, fmt.Errorf("发起人所在部门(ID=%d)没有其他用户", deptID)
		}
		return uniqueUint(ids), nil

	case "starterDeptLeader":
		deptID, err := flowService.starterDeptID(ctx, starter)
		if err != nil {
			return nil, err
		}
		leaderID, lErr := flowService.deptLeaderID(ctx, deptID)
		if lErr != nil {
			return nil, lErr
		}
		return []uint{leaderID}, nil

	case "starterDeptLeaderRecursive":
		deptID, err := flowService.starterDeptID(ctx, starter)
		if err != nil {
			return nil, err
		}
		leaderID, lErr := flowService.deptLeaderRecursive(ctx, deptID)
		if lErr != nil {
			return nil, lErr
		}
		return []uint{leaderID}, nil

	default:
		return nil, fmt.Errorf("未知的办理人来源类型: %s", scope.Type)
	}
}

// starterDeptID 取发起人的主部门 ID。
func (flowService *FlowService) starterDeptID(ctx context.Context, starter uint) (uint, error) {
	if starter == 0 {
		return 0, errors.New("发起人不存在")
	}
	var deptID uint
	err := global.KMA_DB.WithContext(ctx).
		Model(&system.SysUser{}).
		Where("id = ?", starter).
		Pluck("dept_id", &deptID).Error
	if err != nil {
		return 0, fmt.Errorf("查询发起人部门失败: %w", err)
	}
	if deptID == 0 {
		return 0, errors.New("发起人未配置主部门")
	}
	return deptID, nil
}

// deptLeaderID 取指定部门的负责人 ID（leader_id 为 0 视为未配置）。
func (flowService *FlowService) deptLeaderID(ctx context.Context, deptID uint) (uint, error) {
	var leaderID uint
	err := global.KMA_DB.WithContext(ctx).
		Model(&system.SysDepartment{}).
		Where("id = ?", deptID).
		Pluck("leader_id", &leaderID).Error
	if err != nil {
		return 0, fmt.Errorf("查询部门负责人失败: %w", err)
	}
	if leaderID == 0 {
		return 0, fmt.Errorf("部门(ID=%d)未配置负责人", deptID)
	}
	return leaderID, nil
}

// deptLeaderRecursive 取指定部门的负责人 ID；若未配置则沿 Ancestors 祖级链向上查找直到非空。
func (flowService *FlowService) deptLeaderRecursive(ctx context.Context, deptID uint) (uint, error) {
	current := deptID
	visited := map[uint]struct{}{current: {}}
	for current != 0 {
		var dept system.SysDepartment
		err := global.KMA_DB.WithContext(ctx).
			Select("id, leader_id, ancestors, parent_id").
			First(&dept, current).Error
		if err != nil {
			return 0, fmt.Errorf("查询部门(ID=%d)失败: %w", current, err)
		}
		if dept.LeaderId > 0 {
			return dept.LeaderId, nil
		}
		nextParent := dept.ParentId
		if nextParent == 0 {
			nextParent = flowService.nextAncestor(dept.Ancestors, current)
		}
		if nextParent == 0 || nextParent == current {
			break
		}
		if _, seen := visited[nextParent]; seen {
			break // 防御环
		}
		visited[nextParent] = struct{}{}
		current = nextParent
	}
	return 0, fmt.Errorf("发起人部门(ID=%d)及其上级链均未配置负责人", deptID)
}

// nextAncestor 兼容不含自身的标准祖级链和少量包含自身的旧数据。
func (flowService *FlowService) nextAncestor(ancestors string, current uint) uint {
	ancestors = strings.TrimSpace(ancestors)
	if ancestors == "" {
		return 0
	}
	parts := strings.Split(strings.Trim(ancestors, ","), ",")
	var last uint
	for i, p := range parts {
		var v uint
		_, _ = fmt.Sscanf(strings.TrimSpace(p), "%d", &v)
		if v == current && i > 0 {
			var parent uint
			_, _ = fmt.Sscanf(strings.TrimSpace(parts[i-1]), "%d", &parent)
			return parent
		}
		if v > 0 {
			last = v
		}
	}
	return last
}

// parseAssigneeScope 把 datatypes.JSON 解析为 AssigneeScope，空数据返回 nil。
func parseAssigneeScope(raw datatypes.JSON) *model.AssigneeScope {
	if len(raw) == 0 {
		return nil
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" || trimmed == "{}" {
		return nil
	}
	var scope model.AssigneeScope
	if err := json.Unmarshal(raw, &scope); err != nil {
		return nil
	}
	if scope.Type == "" {
		return nil
	}
	return &scope
}
