package service

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	system "github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

type GrantService struct{}

type Permission string

const (
	PermissionStart  Permission = "start"
	PermissionView   Permission = "view"
	PermissionEdit   Permission = "edit"
	PermissionManage Permission = "manage"
)

func (s *GrantService) GetGrants(ctx context.Context, flowUUID uuid.UUID) ([]model.FlowGrant, error) {
	if flowUUID == uuid.Nil {
		return nil, errors.New("流程 UUID 不能为空")
	}
	if err := requireFlowPermission(ctx, flowUUID, PermissionManage); err != nil {
		return nil, err
	}
	var grants []model.FlowGrant
	err := global.KMA_DB.WithContext(ctx).Where("flow_uuid = ?", flowUUID).
		Order("authority_id asc, id asc").Find(&grants).Error
	return grants, err
}

func (s *GrantService) SetGrants(ctx context.Context, flowUUID uuid.UUID, input []model.FlowGrant) ([]model.FlowGrant, error) {
	if flowUUID == uuid.Nil {
		return nil, errors.New("流程 UUID 不能为空")
	}
	if err := requireFlowPermission(ctx, flowUUID, PermissionManage); err != nil {
		return nil, err
	}
	grants, err := normalizeGrants(flowUUID, input)
	if err != nil {
		return nil, err
	}
	identity, hasIdentity := datascope.FromContext(ctx)
	if hasIdentity && !identity.IsSystem && identity.AuthorityID != 0 {
		grants = ensureFullGrant(grants, flowUUID, identity.AuthorityID)
	}
	maxGrants := RuntimeFlowConfig().MaxGrantsPerFlow
	if len(grants) > maxGrants {
		return nil, fmt.Errorf("流程授权数量 %d 超过授权上限 %d", len(grants), maxGrants)
	}
	if err = validateGrantAuthorities(ctx, grants); err != nil {
		return nil, err
	}

	sort.Slice(grants, func(i, j int) bool { return grants[i].AuthorityID < grants[j].AuthorityID })
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Where("flow_uuid = ?", flowUUID).Delete(new(model.FlowGrant)).Error; err != nil {
			return err
		}
		if len(grants) == 0 {
			return nil
		}
		return tx.Create(&grants).Error
	})
	return grants, err
}

func requireFlowPermission(ctx context.Context, flowUUID uuid.UUID, permission Permission) error {
	allowed, err := (&GrantService{}).HasPermission(ctx, flowUUID, permission)
	if err != nil {
		return ErrFlowPermissionDenied
	}
	if !allowed {
		return ErrFlowPermissionDenied
	}
	return nil
}

func (s *GrantService) HasPermission(ctx context.Context, flowUUID uuid.UUID, permission Permission) (bool, error) {
	permissions, err := s.GetPermissions(ctx, flowUUID)
	if err != nil {
		return false, err
	}
	switch permission {
	case PermissionStart:
		return permissions.CanStart, nil
	case PermissionView:
		return permissions.CanView, nil
	case PermissionEdit:
		return permissions.CanEdit, nil
	case PermissionManage:
		return permissions.CanManage, nil
	default:
		return false, fmt.Errorf("未知流程权限: %s", permission)
	}
}

func (s *GrantService) GetPermissions(ctx context.Context, flowUUID uuid.UUID) (model.FlowDefinitionPermissions, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok {
		return model.FlowDefinitionPermissions{}, errors.New("缺少数据权限身份")
	}
	if identity.IsSystem || identity.AuthorityID == 888 {
		return model.FlowDefinitionPermissions{
			CanStart: true, CanView: true, CanEdit: true, CanManage: true,
		}, nil
	}
	if flowUUID == uuid.Nil || identity.AuthorityID == 0 {
		return model.FlowDefinitionPermissions{}, nil
	}

	query := global.KMA_DB.WithContext(ctx).Model(new(model.FlowGrant)).
		Where("flow_uuid = ? AND authority_id = ?", flowUUID, identity.AuthorityID)
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return model.FlowDefinitionPermissions{}, err
	}
	if count == 0 {
		return model.FlowDefinitionPermissions{}, nil
	}
	var grant model.FlowGrant
	result := query.Limit(1).Find(&grant)
	if result.Error != nil {
		return model.FlowDefinitionPermissions{}, result.Error
	}
	if result.RowsAffected == 0 {
		return model.FlowDefinitionPermissions{}, nil
	}
	permissions := model.FlowDefinitionPermissions{
		CanStart: grant.CanStart, CanView: grant.CanView,
		CanEdit: grant.CanEdit, CanManage: grant.CanManage,
	}
	if permissions.CanManage {
		permissions.CanStart = true
		permissions.CanView = true
		permissions.CanEdit = true
	} else if permissions.CanEdit {
		permissions.CanView = true
	}
	return permissions, nil
}

func normalizeGrants(flowUUID uuid.UUID, input []model.FlowGrant) ([]model.FlowGrant, error) {
	seen := make(map[uint]struct{}, len(input))
	result := make([]model.FlowGrant, 0, len(input))
	for _, grant := range input {
		if grant.AuthorityID == 0 {
			return nil, errors.New("授权角色不能为空")
		}
		if _, exists := seen[grant.AuthorityID]; exists {
			return nil, fmt.Errorf("角色 %d 重复授权", grant.AuthorityID)
		}
		seen[grant.AuthorityID] = struct{}{}
		grant.ID = 0
		grant.FlowUUID = flowUUID
		if grant.CanManage {
			grant.CanStart = true
			grant.CanView = true
			grant.CanEdit = true
		}
		if grant.CanEdit {
			grant.CanView = true
		}
		if !grant.CanStart && !grant.CanView && !grant.CanEdit && !grant.CanManage {
			continue
		}
		result = append(result, grant)
	}
	return result, nil
}

func ensureFullGrant(grants []model.FlowGrant, flowUUID uuid.UUID, authorityID uint) []model.FlowGrant {
	for index := range grants {
		if grants[index].AuthorityID != authorityID {
			continue
		}
		grants[index].CanStart = true
		grants[index].CanView = true
		grants[index].CanEdit = true
		grants[index].CanManage = true
		return grants
	}
	return append(grants, model.FlowGrant{
		FlowUUID: flowUUID, AuthorityID: authorityID,
		CanStart: true, CanView: true, CanEdit: true, CanManage: true,
	})
}

func validateGrantAuthorities(ctx context.Context, grants []model.FlowGrant) error {
	if len(grants) == 0 {
		return nil
	}
	ids := make([]uint, 0, len(grants))
	for _, grant := range grants {
		ids = append(ids, grant.AuthorityID)
	}
	var count int64
	err := global.KMA_DB.WithContext(ctx).Model(new(system.SysAuthority)).
		Where("authority_id IN ?", ids).
		Distinct("authority_id").
		Count(&count).Error
	if err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return errors.New("授权角色不存在或已删除")
	}
	return nil
}
