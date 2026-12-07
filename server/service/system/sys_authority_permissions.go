package system

import (
	"context"
	"errors"
	"sort"

	"github.com/kumo-group/koauth/core/global"
	req "github.com/kumo-group/koauth/model/request"
	res "github.com/kumo-group/koauth/model/response"
	model "github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

type AuthorityPermissionService struct{}

var AuthorityPermissionServiceApp = new(AuthorityPermissionService)

func (s *AuthorityPermissionService) Get(ctx context.Context, actor, id uint) (res.AuthorityPermissionConfig, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	var config res.AuthorityPermissionConfig
	err := permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
		if err := permissionCheckRole(tx, actor, id); err != nil {
			return err
		}
		var err error
		config, err = loadAuthorityPermissionConfig(tx, id, nil, nil)
		return err
	})
	return config, err
}

func (s *AuthorityPermissionService) Preview(ctx context.Context, actor uint, draft req.AuthorityPermissionSave) (res.AuthorityPermissionConfig, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	var config res.AuthorityPermissionConfig
	err := permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		config, err = validateAuthorityPermissionDraft(tx, actor, draft, false)
		return err
	})
	return config, err
}

func saveAuthorityPermissionDraft(ctx context.Context, db *gorm.DB, actor uint, draft req.AuthorityPermissionSave) (res.AuthorityPermissionConfig, error) {
	config, err := validateAuthorityPermissionDraft(db, actor, draft, true)
	if err != nil {
		return config, err
	}
	if err = storeIndividualPermissionResources(db, draft.AuthorityId, config.Direct); err != nil {
		return config, err
	}
	if err = storeAuthorityGroupBindings(db, draft.AuthorityId, config.PermissionGroupIDs); err != nil {
		return config, err
	}
	// 版本递增保证 RowsAffected 始终为 1：MySQL 在值未变化时返回 0，不能据此判断冲突。
	update := db.Model(&model.SysAuthority{}).
		Where("authority_id = ? AND permission_revision = ?", draft.AuthorityId, draft.Revision).
		Updates(map[string]any{
			"default_router":      config.DefaultRouter,
			"permission_revision": gorm.Expr("permission_revision + 1"),
		})
	if update.Error != nil {
		return config, update.Error
	}
	if update.RowsAffected != 1 {
		return config, ErrPermissionRevisionConflict
	}
	return loadAuthorityPermissionConfig(db, draft.AuthorityId, nil, nil)
}

func (s *AuthorityPermissionService) Save(ctx context.Context, actor uint, draft req.AuthorityPermissionSave) (res.AuthorityPermissionConfig, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	var config res.AuthorityPermissionConfig
	err := permissionPublish([]uint{draft.AuthorityId}, func() error {
		return permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			var err error
			config, err = saveAuthorityPermissionDraft(ctx, tx, actor, draft)
			return err
		})
	})
	return config, err
}

func (s *AuthorityPermissionService) Catalog(ctx context.Context, actor uint) (res.PermissionCatalog, error) {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	db := permissionDB(ctx)
	role, err := permissionRole(db, actor)
	if err != nil {
		return res.PermissionCatalog{}, err
	}
	catalog := res.PermissionCatalog{APIs: []model.SysApi{}, Menus: []model.SysBaseMenu{}}
	idx, err := permissionIndex(db)
	if err != nil {
		return catalog, err
	}
	catalog.ResourceRevision = permissionResourceRevision(idx)
	apis := []model.SysApi{}
	menus := []model.SysBaseMenu{}
	for _, api := range idx.apis {
		apis = append(apis, api)
	}
	for _, menu := range idx.menus {
		menus = append(menus, menu)
	}
	sort.Slice(apis, func(i, j int) bool {
		if apis[i].ApiGroup == apis[j].ApiGroup {
			return apis[i].ID < apis[j].ID
		}
		return apis[i].ApiGroup < apis[j].ApiGroup
	})
	sort.Slice(menus, func(i, j int) bool {
		if menus[i].Sort == menus[j].Sort {
			return menus[i].ID < menus[j].ID
		}
		return menus[i].Sort < menus[j].Sort
	})
	strict := global.KMA_CONFIG.System.UseStrictAuth && (role.ParentId == nil || *role.ParentId != 0)
	apiAllowed, menuAllowed, buttonAllowed := map[string]bool{}, map[uint]bool{}, map[uint]bool{}
	if strict {
		actorEffective, err := loadRoleEffective(db, actor)
		if err != nil {
			return catalog, err
		}
		for _, api := range actorEffective.APIs {
			apiAllowed[permissionAPIKey(api)] = true
		}
		for _, id := range actorEffective.MenuIDs {
			menuAllowed[id] = true
		}
		for _, id := range actorEffective.ButtonIDs {
			buttonAllowed[id] = true
		}
	}
	for _, api := range apis {
		if !strict || apiAllowed[permissionAPIKey(req.CasbinInfo{Path: api.Path, Method: api.Method})] {
			catalog.APIs = append(catalog.APIs, api)
		}
	}
	tree := map[uint][]model.SysBaseMenu{}
	for _, menu := range menus {
		if strict && !menuAllowed[menu.ID] {
			continue
		}
		menu.Children = []model.SysBaseMenu{}
		buttons := []model.SysBaseMenuBtn{}
		for _, button := range idx.buttons {
			if button.SysBaseMenuID == menu.ID && (!strict || buttonAllowed[button.ID]) {
				buttons = append(buttons, button)
			}
		}
		sort.Slice(buttons, func(i, j int) bool { return buttons[i].ID < buttons[j].ID })
		menu.MenuBtn = buttons
		tree[menu.ParentId] = append(tree[menu.ParentId], menu)
	}
	var build func(uint, map[uint]bool) []model.SysBaseMenu
	build = func(id uint, seen map[uint]bool) []model.SysBaseMenu {
		result := []model.SysBaseMenu{}
		for _, menu := range tree[id] {
			if seen[menu.ID] {
				continue
			}
			next := map[uint]bool{}
			for k, v := range seen {
				next[k] = v
			}
			next[menu.ID] = true
			menu.Children = build(menu.ID, next)
			result = append(result, menu)
		}
		return result
	}
	catalog.Menus = build(0, map[uint]bool{})
	latest, err := permissionIndex(db)
	if err != nil {
		return catalog, err
	}
	if catalog.ResourceRevision != permissionResourceRevision(latest) {
		return catalog, ErrPermissionRevisionConflict
	}
	return catalog, nil
}

func authorityPermissionDraft(config res.AuthorityPermissionConfig) req.AuthorityPermissionSave {
	return req.AuthorityPermissionSave{ResourceRevision: config.ResourceRevision, AuthorityId: config.AuthorityId, Direct: config.Direct, PermissionGroupIDs: config.PermissionGroupIDs, GroupRevisions: config.GroupRevisions, Revision: config.Revision, DefaultRouter: config.DefaultRouter}
}

func mutateDirectPermissions(ctx context.Context, actor, roleID uint, mutate func(*gorm.DB, req.PermissionResources) (req.PermissionResources, error)) error {
	permissionConfigMu.Lock()
	defer permissionConfigMu.Unlock()
	return permissionPublish([]uint{roleID}, func() error {
		return permissionDB(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			if err := permissionCheckRole(tx, actor, roleID); err != nil {
				return err
			}
			config, err := loadAuthorityPermissionConfig(tx, roleID, nil, nil)
			if err != nil {
				return err
			}
			updated, err := mutate(tx, config.Direct)
			if err != nil {
				return err
			}
			// 旧授权入口只改角色自己的单独权限，不校验首页，也不触碰权限组绑定。
			if err = storeIndividualPermissionResources(tx, roleID, updated); err != nil {
				return err
			}
			return bumpAuthorityRevisions(ctx, tx, []uint{roleID})
		})
	})
}

func (s *AuthorityPermissionService) SetDirectAPIs(ctx context.Context, actor, roleID uint, apis []req.CasbinInfo) error {
	return mutateDirectPermissions(ctx, actor, roleID, func(db *gorm.DB, r req.PermissionResources) (req.PermissionResources, error) {
		idx, err := permissionIndex(db)
		if err != nil {
			return r, err
		}
		ids := map[string]uint{}
		for _, api := range idx.apis {
			ids[permissionAPIKey(req.CasbinInfo{Path: api.Path, Method: api.Method})] = api.ID
		}
		r.APIIDs = []uint{}
		r.LegacyAPIs = []req.CasbinInfo{}
		for _, api := range apis {
			if id := ids[permissionAPIKey(api)]; id != 0 {
				r.APIIDs = append(r.APIIDs, id)
			} else {
				r.LegacyAPIs = append(r.LegacyAPIs, api)
			}
		}
		return r, nil
	})
}

func (s *AuthorityPermissionService) SetDirectMenus(ctx context.Context, actor, roleID uint, ids []uint) error {
	return mutateDirectPermissions(ctx, actor, roleID, func(db *gorm.DB, r req.PermissionResources) (req.PermissionResources, error) {
		r.MenuIDs = permissionIDs(ids)
		return r, nil
	})
}

func (s *AuthorityPermissionService) SetDirectButtons(ctx context.Context, actor, roleID, menuID uint, ids []uint) error {
	return mutateDirectPermissions(ctx, actor, roleID, func(db *gorm.DB, r req.PermissionResources) (req.PermissionResources, error) {
		idx, err := permissionIndex(db)
		if err != nil {
			return r, err
		}
		selected := map[uint]bool{}
		for _, id := range r.ButtonIDs {
			if idx.buttons[id].SysBaseMenuID != menuID {
				selected[id] = true
			}
		}
		for _, id := range ids {
			button, ok := idx.buttons[id]
			if !ok || button.SysBaseMenuID != menuID {
				return r, errors.New("按钮不属于指定菜单")
			}
			selected[id] = true
		}
		r.ButtonIDs = []uint{}
		for id := range selected {
			r.ButtonIDs = append(r.ButtonIDs, id)
		}
		sort.Slice(r.ButtonIDs, func(i, j int) bool { return r.ButtonIDs[i] < r.ButtonIDs[j] })
		return r, nil
	})
}
