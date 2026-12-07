package system

import (
	"context"
	"errors"
	"strconv"

	adapter "github.com/casbin/gorm-adapter/v3"
	req "github.com/kumo-group/koauth/model/request"
	res "github.com/kumo-group/koauth/model/response"
	model "github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

// resourceAuthorityIDs 读取拥有该资源的角色（只看单独授权）。
func resourceAuthorityIDs(db *gorm.DB, kind string, id uint, path, method string) ([]uint, error) {
	var ids []uint
	if kind == "menu" {
		var values []string
		if err := db.Model(&model.SysAuthorityMenu{}).Where("sys_base_menu_id = ?", id).
			Pluck("sys_authority_authority_id", &values).Error; err != nil {
			return nil, err
		}
		for _, value := range values {
			roleID, err := strconv.ParseUint(value, 10, 64)
			if err != nil {
				return nil, errors.New("菜单授权包含非法角色ID")
			}
			ids = append(ids, uint(roleID))
		}
		return permissionIDs(ids), nil
	}
	var values []string
	if err := db.Model(&adapter.CasbinRule{}).Where("ptype = ? AND v1 = ? AND v2 = ?", "p", path, method).
		Pluck("v0", &values).Error; err != nil {
		return nil, err
	}
	for _, value := range values {
		roleID, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return nil, errors.New("API有效策略包含非法角色ID")
		}
		ids = append(ids, uint(roleID))
	}
	return permissionIDs(ids), nil
}

func permissionResourceID(db *gorm.DB, kind string, menuID uint, path, method string) (uint, error) {
	if kind == "menu" {
		var menu model.SysBaseMenu
		if err := db.First(&menu, menuID).Error; err != nil {
			return 0, errors.New("菜单不存在")
		}
		return menu.ID, nil
	}
	var api model.SysApi
	if err := db.Where("path = ? AND method = ?", path, method).First(&api).Error; err != nil {
		return 0, errors.New("API不存在")
	}
	return api.ID, nil
}

func permissionContains(ids []uint, id uint) bool {
	for _, value := range ids {
		if value == id {
			return true
		}
	}
	return false
}

func permissionResourceRoles(db *gorm.DB, actor uint, kind string, id uint, path, method string) (res.PermissionResourceRoles, error) {
	result := res.PermissionResourceRoles{AuthorityIDs: []uint{}, DirectAuthorityIDs: []uint{}, EffectiveAuthorityIDs: []uint{}, Sources: map[string][]res.PermissionSource{}, Revisions: []req.AuthorityPermissionRevision{}}
	if _, err := permissionRole(db, actor); err != nil {
		return result, err
	}
	idx, err := permissionIndex(db)
	if err != nil {
		return result, err
	}
	result.ResourceRevision = permissionResourceRevision(idx)
	r := emptyPermissionResources()
	if kind == "menu" {
		r.MenuIDs = []uint{id}
	} else {
		r.APIIDs = []uint{id}
	}
	if err = checkPermissionResources(db, actor, idx, r); err != nil {
		return result, err
	}
	var roles []model.SysAuthority
	if err = db.Order("authority_id").Find(&roles).Error; err != nil {
		return result, err
	}
	for _, role := range roles {
		if err = permissionCheckRole(db, actor, role.AuthorityId); err != nil {
			continue
		}
		config, err := loadAuthorityPermissionConfig(db, role.AuthorityId, nil, nil)
		if err != nil {
			return result, err
		}
		result.Revisions = append(result.Revisions, req.AuthorityPermissionRevision{AuthorityId: role.AuthorityId, Revision: config.Revision})
		direct, effective := false, false
		key := permissionSourceKey(kind, id)
		if kind == "menu" {
			direct = permissionContains(config.Direct.MenuIDs, id)
			effective = permissionContains(config.Effective.MenuIDs, id)
		} else {
			direct = permissionContains(config.Direct.APIIDs, id)
			for _, api := range config.Direct.LegacyAPIs {
				if api.Path == path && api.Method == method {
					direct = true
				}
			}
			for _, api := range config.Effective.APIs {
				if api.Path == path && api.Method == method {
					effective = true
				}
			}
		}
		if direct {
			result.DirectAuthorityIDs = append(result.DirectAuthorityIDs, role.AuthorityId)
		}
		if effective {
			result.EffectiveAuthorityIDs = append(result.EffectiveAuthorityIDs, role.AuthorityId)
			sources := append([]res.PermissionSource{}, config.Sources[key]...)
			if kind == "api" {
				sources = append(sources, config.Sources["api:"+method+" "+path]...)
			}
			for _, source := range sources {
				appendPermissionSource(result.Sources, strconv.FormatUint(uint64(role.AuthorityId), 10), source)
			}
		}
	}
	result.AuthorityIDs = append([]uint{}, result.EffectiveAuthorityIDs...)
	if err := validatePermissionResourceRevision(db, result.ResourceRevision); err != nil {
		return result, err
	}
	return result, nil
}

func (s *AuthorityPermissionService) GetDirectApiRoles(ctx context.Context, actor uint, path, method string) (res.PermissionResourceRoles, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	var result res.PermissionResourceRoles
	err := permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
		id, err := permissionResourceID(tx, "api", 0, path, method)
		if err != nil {
			return err
		}
		result, err = permissionResourceRoles(tx, actor, "api", id, path, method)
		return err
	})
	return result, err
}

func (s *AuthorityPermissionService) GetDirectMenuRoles(ctx context.Context, actor, menuID uint) (res.PermissionResourceRoles, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	var result res.PermissionResourceRoles
	err := permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
		id, err := permissionResourceID(tx, "menu", menuID, "", "")
		if err != nil {
			return err
		}
		result, err = permissionResourceRoles(tx, actor, "menu", id, "", "")
		return err
	})
	return result, err
}

func setPermissionResourceRoles(ctx context.Context, actor uint, kind string, menuID uint, path, method string, roleIDs []uint, versions []req.AuthorityPermissionRevision, resourceRevisions ...string) error {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	// The publication guard covers old direct roles and requested roles. The DB
	// lock below re-reads the actual set and optimistic revisions before changes.
	id, err := permissionResourceID(permissionDB(ctx), kind, menuID, path, method)
	if err != nil {
		return err
	}
	oldIDs, err := resourceAuthorityIDs(permissionDB(ctx), kind, id, path, method)
	if err != nil {
		return err
	}
	guardIDs := permissionIDs(append(oldIDs, roleIDs...))
	err = permissionPublish(guardIDs, func() error {
		return permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			if len(resourceRevisions) > 0 {
				if err := validatePermissionResourceRevision(tx, resourceRevisions[0]); err != nil {
					return err
				}
			}
			id, err := permissionResourceID(tx, kind, menuID, path, method)
			if err != nil {
				return err
			}
			current, err := resourceAuthorityIDs(tx, kind, id, path, method)
			if err != nil {
				return err
			}
			expected := map[uint]uint64{}
			for _, version := range versions {
				if _, exists := expected[version.AuthorityId]; exists {
					return errors.New("角色版本重复")
				}
				expected[version.AuthorityId] = version.Revision
			}
			for _, roleID := range permissionIDs(append(current, roleIDs...)) {
				if err = permissionCheckRole(tx, actor, roleID); err != nil {
					return err
				}
				config, err := loadAuthorityPermissionConfig(tx, roleID, nil, nil)
				if err != nil {
					return err
				}
				if expected[roleID] != config.Revision {
					return ErrPermissionRevisionConflict
				}
				draft := authorityPermissionDraft(config)
				selected := permissionContains(roleIDs, roleID)
				if kind == "menu" {
					out := []uint{}
					for _, menu := range draft.Direct.MenuIDs {
						if menu != id {
							out = append(out, menu)
						}
					}
					if selected {
						out = append(out, id)
					}
					draft.Direct.MenuIDs = out
				} else {
					out := []uint{}
					for _, api := range draft.Direct.APIIDs {
						if api != id {
							out = append(out, api)
						}
					}
					if selected {
						out = append(out, id)
					}
					draft.Direct.APIIDs = out
					legacy := []req.CasbinInfo{}
					for _, api := range draft.Direct.LegacyAPIs {
						if api.Path != path || api.Method != method {
							legacy = append(legacy, api)
						}
					}
					draft.Direct.LegacyAPIs = legacy
				}
				if _, err = saveAuthorityPermissionDraft(ctx, tx, actor, draft); err != nil {
					return err
				}
			}
			return nil
		})
	})
	return err
}

func (s *AuthorityPermissionService) SetDirectApiRoles(ctx context.Context, actor uint, path, method string, ids []uint, versions []req.AuthorityPermissionRevision, resourceRevisions ...string) error {
	return setPermissionResourceRoles(ctx, actor, "api", 0, path, method, ids, versions, resourceRevisions...)
}

func (s *AuthorityPermissionService) SetDirectMenuRoles(ctx context.Context, actor, menuID uint, ids []uint, versions []req.AuthorityPermissionRevision, resourceRevisions ...string) error {
	return setPermissionResourceRoles(ctx, actor, "menu", menuID, "", "", ids, versions, resourceRevisions...)
}
