package system

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/kumo-group/koauth/core/global"
	req "github.com/kumo-group/koauth/model/request"
	res "github.com/kumo-group/koauth/model/response"
	model "github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

var (
	ErrPermissionRevisionConflict = errors.New("权限配置已变化，请刷新后重新预览")
	permissionConfigMu            sync.Mutex
	permissionPublish             = model.WithPermissionPublication
)

func permissionDB(ctx context.Context) *gorm.DB { return global.KMA_DB.WithContext(ctx) }

func permissionRole(db *gorm.DB, id uint) (model.SysAuthority, error) {
	var role model.SysAuthority
	if id == 0 {
		return role, errors.New("角色ID不能为空")
	}
	err := db.Where("authority_id = ?", id).First(&role).Error
	if err != nil {
		return role, errors.New("角色不存在")
	}
	return role, nil
}

func permissionGroup(db *gorm.DB, id uint) (model.SysPermissionGroup, error) {
	var group model.SysPermissionGroup
	if id == 0 {
		return group, errors.New("权限组ID不能为空")
	}
	err := db.First(&group, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return group, errors.New("权限组不存在")
	}
	if err != nil {
		return group, fmt.Errorf("查询权限组失败: %w", err)
	}
	return group, nil
}

func permissionIDs(ids []uint) []uint {
	set := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if id != 0 {
			set[id] = struct{}{}
		}
	}
	out := make([]uint, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func permissionAPIKey(api req.CasbinInfo) string { return api.Method + " " + api.Path }

func normalizePermissionResources(resources req.PermissionResources) req.PermissionResources {
	resources.APIIDs = permissionIDs(resources.APIIDs)
	resources.MenuIDs = permissionIDs(resources.MenuIDs)
	resources.ButtonIDs = permissionIDs(resources.ButtonIDs)
	set := make(map[string]req.CasbinInfo)
	for _, api := range resources.LegacyAPIs {
		set[permissionAPIKey(api)] = api
	}
	resources.LegacyAPIs = make([]req.CasbinInfo, 0, len(set))
	for _, api := range set {
		resources.LegacyAPIs = append(resources.LegacyAPIs, api)
	}
	sort.Slice(resources.LegacyAPIs, func(i, j int) bool {
		return permissionAPIKey(resources.LegacyAPIs[i]) < permissionAPIKey(resources.LegacyAPIs[j])
	})
	return resources
}

func emptyPermissionResources() req.PermissionResources {
	return req.PermissionResources{APIIDs: []uint{}, MenuIDs: []uint{}, ButtonIDs: []uint{}, LegacyAPIs: []req.CasbinInfo{}}
}

func validatePermissionResourceIDs(resources req.PermissionResources) error {
	for _, ids := range [][]uint{resources.APIIDs, resources.MenuIDs, resources.ButtonIDs} {
		for _, id := range ids {
			if id == 0 {
				return errors.New("权限资源ID不能为空")
			}
		}
	}
	return nil
}

func groupPermissionResources(db *gorm.DB, groupID uint) (req.PermissionResources, error) {
	r := emptyPermissionResources()
	if err := db.Model(&model.SysPermissionGroupAPI{}).Where("permission_group_id = ?", groupID).Pluck("api_id", &r.APIIDs).Error; err != nil {
		return r, err
	}
	if err := db.Model(&model.SysPermissionGroupMenu{}).Where("permission_group_id = ?", groupID).Pluck("menu_id", &r.MenuIDs).Error; err != nil {
		return r, err
	}
	if err := db.Model(&model.SysPermissionGroupButton{}).Where("permission_group_id = ?", groupID).Pluck("button_id", &r.ButtonIDs).Error; err != nil {
		return r, err
	}
	return normalizePermissionResources(r), nil
}

func groupPermissionDetail(db *gorm.DB, group model.SysPermissionGroup) (res.PermissionGroupDetail, error) {
	detail := res.PermissionGroupDetail{SysPermissionGroup: group}
	r, err := groupPermissionResources(db, group.ID)
	if err != nil {
		return detail, err
	}
	detail.Resources = r
	detail.Counts = res.PermissionCounts{APIs: len(r.APIIDs), Menus: len(r.MenuIDs), Buttons: len(r.ButtonIDs)}
	err = db.Model(&model.SysAuthorityPermissionGroup{}).Where("permission_group_id = ?", group.ID).Count(&detail.AuthorityCount).Error
	return detail, err
}

func permissionCheckRole(db *gorm.DB, actorID, targetID uint) error {
	actor, err := permissionRole(db, actorID)
	if err != nil {
		return err
	}
	if _, err = permissionRole(db, targetID); err != nil {
		return err
	}
	if !global.KMA_CONFIG.System.UseStrictAuth {
		return nil
	}
	if actor.ParentId == nil {
		return errors.New("角色层级配置异常")
	}
	if *actor.ParentId == 0 && actorID == targetID {
		return nil
	}
	var roles []model.SysAuthority
	if err = db.Select("authority_id", "parent_id").Find(&roles).Error; err != nil {
		return err
	}
	parents := make(map[uint]uint, len(roles))
	for _, role := range roles {
		if role.ParentId != nil {
			parents[role.AuthorityId] = *role.ParentId
		}
	}
	seen := make(map[uint]bool)
	for id := targetID; id != 0 && !seen[id]; id = parents[id] {
		seen[id] = true
		if parents[id] == actorID {
			return nil
		}
	}
	return errors.New("无权管理此角色")
}

type permissionCatalogIndex struct {
	apis    map[uint]model.SysApi
	menus   map[uint]model.SysBaseMenu
	buttons map[uint]model.SysBaseMenuBtn
}

func permissionIndex(db *gorm.DB) (permissionCatalogIndex, error) {
	idx := permissionCatalogIndex{apis: map[uint]model.SysApi{}, menus: map[uint]model.SysBaseMenu{}, buttons: map[uint]model.SysBaseMenuBtn{}}
	var apis []model.SysApi
	var menus []model.SysBaseMenu
	var buttons []model.SysBaseMenuBtn
	if err := db.Find(&apis).Error; err != nil {
		return idx, err
	}
	if err := db.Find(&menus).Error; err != nil {
		return idx, err
	}
	if err := db.Find(&buttons).Error; err != nil {
		return idx, err
	}
	for _, a := range apis {
		idx.apis[a.ID] = a
	}
	for _, m := range menus {
		idx.menus[m.ID] = m
	}
	for _, b := range buttons {
		idx.buttons[b.ID] = b
	}
	return idx, nil
}

func permissionSourceKey(kind string, id uint) string {
	return kind + ":" + strconv.FormatUint(uint64(id), 10)
}

func appendPermissionSource(sources map[string][]res.PermissionSource, key string, source res.PermissionSource) {
	for _, old := range sources[key] {
		if old == source {
			return
		}
	}
	sources[key] = append(sources[key], source)
}

func expandPermissionResources(idx permissionCatalogIndex, entries []permissionEntry) (res.EffectivePermissions, map[string][]res.PermissionSource, error) {
	effective := res.EffectivePermissions{APIIDs: []uint{}, APIs: []req.CasbinInfo{}, MenuIDs: []uint{}, ButtonIDs: []uint{}}
	sources := map[string][]res.PermissionSource{}
	apis, menus, buttons := map[uint]bool{}, map[uint]bool{}, map[uint]bool{}
	apiPaths := map[string]req.CasbinInfo{}
	registered := map[string]uint{}
	for _, api := range idx.apis {
		registered[permissionAPIKey(req.CasbinInfo{Path: api.Path, Method: api.Method})] = api.ID
	}
	var addMenu func(uint, res.PermissionSource, map[uint]bool) error
	addMenu = func(id uint, source res.PermissionSource, seen map[uint]bool) error {
		menu, ok := idx.menus[id]
		if !ok {
			return fmt.Errorf("菜单 %d 不存在或已删除", id)
		}
		if seen[id] {
			return errors.New("菜单层级存在循环")
		}
		seen[id] = true
		menus[id] = true
		appendPermissionSource(sources, permissionSourceKey("menu", id), source)
		if menu.ParentId != 0 {
			derived := source
			derived.Type = "derived"
			derived.Reason = "子菜单所需父目录"
			if err := addMenu(menu.ParentId, derived, seen); err != nil {
				return err
			}
		}
		return nil
	}
	for _, entry := range entries {
		for _, id := range entry.resources.APIIDs {
			api, ok := idx.apis[id]
			if !ok {
				return effective, sources, fmt.Errorf("API %d 不存在或已删除", id)
			}
			apis[id] = true
			path := req.CasbinInfo{Path: api.Path, Method: api.Method}
			apiPaths[permissionAPIKey(path)] = path
			appendPermissionSource(sources, permissionSourceKey("api", id), entry.source)
		}
		for _, path := range entry.resources.LegacyAPIs {
			if path.Path == "" || path.Method == "" {
				return effective, sources, errors.New("历史API路径和方法不能为空")
			}
			apiPaths[permissionAPIKey(path)] = path
			appendPermissionSource(sources, "api:"+permissionAPIKey(path), entry.source)
			// A historically unregistered tuple may acquire a catalog entry later.
			// Explain its direct source alongside group sources for that same API,
			// while retaining the original historical source row unchanged.
			if id := registered[permissionAPIKey(path)]; id != 0 {
				apis[id] = true
				appendPermissionSource(sources, permissionSourceKey("api", id), entry.source)
			}
		}
		for _, id := range entry.resources.MenuIDs {
			if err := addMenu(id, entry.source, map[uint]bool{}); err != nil {
				return effective, sources, err
			}
		}
		for _, id := range entry.resources.ButtonIDs {
			button, ok := idx.buttons[id]
			if !ok {
				return effective, sources, fmt.Errorf("按钮 %d 不存在或已删除", id)
			}
			buttons[id] = true
			appendPermissionSource(sources, permissionSourceKey("button", id), entry.source)
			derived := entry.source
			derived.Type = "derived"
			derived.Reason = "按钮所属菜单"
			if err := addMenu(button.SysBaseMenuID, derived, map[uint]bool{}); err != nil {
				return effective, sources, err
			}
		}
	}
	for id := range apis {
		effective.APIIDs = append(effective.APIIDs, id)
	}
	for id := range menus {
		effective.MenuIDs = append(effective.MenuIDs, id)
	}
	for id := range buttons {
		effective.ButtonIDs = append(effective.ButtonIDs, id)
	}
	effective.APIIDs = permissionIDs(effective.APIIDs)
	effective.MenuIDs = permissionIDs(effective.MenuIDs)
	effective.ButtonIDs = permissionIDs(effective.ButtonIDs)
	for _, path := range apiPaths {
		effective.APIs = append(effective.APIs, path)
	}
	sort.Slice(effective.APIs, func(i, j int) bool { return permissionAPIKey(effective.APIs[i]) < permissionAPIKey(effective.APIs[j]) })
	return effective, sources, nil
}

type permissionEntry struct {
	resources req.PermissionResources
	source    res.PermissionSource
}

func permissionDefaultRouter(idx permissionCatalogIndex, effective res.EffectivePermissions, name string) (string, bool, []string) {
	allowed := map[uint]bool{}
	for _, id := range effective.MenuIDs {
		allowed[id] = true
	}
	parents := map[uint]bool{}
	for _, menu := range idx.menus {
		parents[menu.ParentId] = true
	}
	var enterable []model.SysBaseMenu
	for id := range allowed {
		menu := idx.menus[id]
		if !parents[id] && !strings.HasPrefix(menu.Path, "http") && menu.Component != "" && !strings.Contains(menu.Component, "routerHolder") {
			enterable = append(enterable, menu)
		}
	}
	if len(enterable) == 0 {
		return "", true, []string{}
	}
	for _, menu := range enterable {
		if menu.Name == name {
			return name, true, []string{}
		}
	}
	return name, false, []string{"默认首页不在最终可访问菜单中，请选择新的首页"}
}

// loadRoleEffective 计算角色的生效权限：单独授权 ∪ 已绑定且启用的权限组。
// 菜单会补齐祖先、按钮会带出所属菜单，与鉴权读取保持同一套派生规则。
func loadRoleEffective(db *gorm.DB, roleID uint) (res.EffectivePermissions, error) {
	individual, err := individualPermissionResources(db, roleID)
	if err != nil {
		return res.EffectivePermissions{}, err
	}
	var groupIDs []uint
	if err = db.Model(&model.SysAuthorityPermissionGroup{}).Where("authority_id = ?", roleID).Pluck("permission_group_id", &groupIDs).Error; err != nil {
		return res.EffectivePermissions{}, err
	}
	entries := []permissionEntry{{resources: individual, source: res.PermissionSource{Type: "direct", Name: "单独授权"}}}
	for _, id := range permissionIDs(groupIDs) {
		group, err := permissionGroup(db, id)
		if err != nil {
			return res.EffectivePermissions{}, err
		}
		if !group.Enabled {
			continue
		}
		resources, err := groupPermissionResources(db, id)
		if err != nil {
			return res.EffectivePermissions{}, err
		}
		entries = append(entries, permissionEntry{resources: resources, source: res.PermissionSource{Type: "group", GroupID: id, Name: group.Name}})
	}
	idx, err := permissionIndex(db)
	if err != nil {
		return res.EffectivePermissions{}, err
	}
	effective, _, err := expandPermissionResources(idx, entries)
	return effective, err
}

// checkPermissionResources 校验操作者能否转授这些资源。严格模式下按操作者的
// 生效权限判断，因此操作者自身通过权限组获得的资源也可以继续转授。
func checkPermissionResources(db *gorm.DB, actorID uint, idx permissionCatalogIndex, resources req.PermissionResources) error {
	effective, _, err := expandPermissionResources(idx, []permissionEntry{{resources: resources}})
	if err != nil {
		return err
	}
	if !global.KMA_CONFIG.System.UseStrictAuth {
		return nil
	}
	actor, err := permissionRole(db, actorID)
	if err != nil {
		return err
	}
	if actor.ParentId != nil && *actor.ParentId == 0 {
		return nil
	}
	actorEffective, err := loadRoleEffective(db, actorID)
	if err != nil {
		return err
	}
	apiSet := map[string]bool{}
	for _, api := range actorEffective.APIs {
		apiSet[permissionAPIKey(api)] = true
	}
	for _, api := range effective.APIs {
		if !apiSet[permissionAPIKey(api)] {
			return errors.New("包含操作者无权授予的API")
		}
	}
	menuSet := map[uint]bool{}
	for _, id := range actorEffective.MenuIDs {
		menuSet[id] = true
	}
	for _, id := range effective.MenuIDs {
		if !menuSet[id] {
			return errors.New("包含操作者无权授予的菜单")
		}
	}
	buttonSet := map[uint]bool{}
	for _, id := range actorEffective.ButtonIDs {
		buttonSet[id] = true
	}
	for _, id := range effective.ButtonIDs {
		if !buttonSet[id] {
			return errors.New("包含操作者无权授予的按钮")
		}
	}
	return nil
}

func loadAuthorityPermissionConfig(db *gorm.DB, roleID uint, draft *req.AuthorityPermissionSave, override *res.PermissionGroupDetail) (res.AuthorityPermissionConfig, error) {
	role, err := permissionRole(db, roleID)
	if err != nil {
		return res.AuthorityPermissionConfig{}, err
	}
	config := res.AuthorityPermissionConfig{AuthorityId: roleID, Revision: role.PermissionRevision, DefaultRouter: role.DefaultRouter, PermissionGroupIDs: []uint{}, PermissionGroups: []res.PermissionGroupDetail{}, GroupRevisions: []req.PermissionGroupRevision{}}
	config.Direct, err = individualPermissionResources(db, roleID)
	if err != nil {
		return config, err
	}
	if err = db.Model(&model.SysAuthorityPermissionGroup{}).Where("authority_id = ?", roleID).Pluck("permission_group_id", &config.PermissionGroupIDs).Error; err != nil {
		return config, err
	}
	if draft != nil {
		config.Direct = normalizePermissionResources(draft.Direct)
		config.PermissionGroupIDs = permissionIDs(draft.PermissionGroupIDs)
		config.DefaultRouter = draft.DefaultRouter
	}
	entries := []permissionEntry{{config.Direct, res.PermissionSource{Type: "direct", Name: "单独授权"}}}
	for _, id := range permissionIDs(config.PermissionGroupIDs) {
		group, err := permissionGroup(db, id)
		if err != nil {
			return config, err
		}
		detail, err := groupPermissionDetail(db, group)
		if err != nil {
			return config, err
		}
		if override != nil && override.ID == id {
			detail = *override
		}
		config.PermissionGroups = append(config.PermissionGroups, detail)
		config.GroupRevisions = append(config.GroupRevisions, req.PermissionGroupRevision{GroupID: id, Revision: detail.Revision})
		if detail.Enabled {
			entries = append(entries, permissionEntry{detail.Resources, res.PermissionSource{Type: "group", GroupID: id, Name: detail.Name}})
		}
	}
	idx, err := permissionIndex(db)
	if err != nil {
		return config, err
	}
	config.Effective, config.Sources, err = expandPermissionResources(idx, entries)
	if err != nil {
		return config, err
	}
	config.ResourceRevision = permissionResourceRevision(idx)
	config.DefaultRouter, config.DefaultRouterValid, config.Warnings = permissionDefaultRouter(idx, config.Effective, config.DefaultRouter)
	// Read-only previews can overlap another process's committed publication;
	// never return a mixed snapshot under READ COMMITTED isolation.
	latest, err := permissionRole(db, roleID)
	if err != nil {
		return config, err
	}
	if latest.PermissionRevision != config.Revision {
		return config, ErrPermissionRevisionConflict
	}
	return config, nil
}

func validateAuthorityPermissionDraft(db *gorm.DB, actorID uint, draft req.AuthorityPermissionSave, requireHomepage bool) (res.AuthorityPermissionConfig, error) {
	if err := validatePermissionResourceRevision(db, draft.ResourceRevision); err != nil {
		return res.AuthorityPermissionConfig{}, err
	}
	if err := validatePermissionResourceIDs(draft.Direct); err != nil {
		return res.AuthorityPermissionConfig{}, err
	}
	for _, id := range draft.PermissionGroupIDs {
		if id == 0 {
			return res.AuthorityPermissionConfig{}, errors.New("权限组ID不能为空")
		}
	}
	if err := permissionCheckRole(db, actorID, draft.AuthorityId); err != nil {
		return res.AuthorityPermissionConfig{}, err
	}
	role, err := permissionRole(db, draft.AuthorityId)
	if err != nil {
		return res.AuthorityPermissionConfig{}, err
	}
	if role.PermissionRevision != draft.Revision {
		return res.AuthorityPermissionConfig{}, ErrPermissionRevisionConflict
	}
	current, err := individualPermissionResources(db, draft.AuthorityId)
	if err != nil {
		return res.AuthorityPermissionConfig{}, err
	}
	// Older callers cannot express unregistered historical rules. Missing/null
	// means retain them; an explicit empty array deliberately removes them.
	if draft.Direct.LegacyAPIs == nil {
		draft.Direct.LegacyAPIs = current.LegacyAPIs
	}
	legacy := map[string]bool{}
	for _, api := range current.LegacyAPIs {
		legacy[permissionAPIKey(api)] = true
	}
	for _, api := range draft.Direct.LegacyAPIs {
		if !legacy[permissionAPIKey(api)] {
			return res.AuthorityPermissionConfig{}, errors.New("不能新增未经登记的历史API权限")
		}
	}
	var bound []uint
	if err = db.Model(&model.SysAuthorityPermissionGroup{}).Where("authority_id = ?", draft.AuthorityId).Pluck("permission_group_id", &bound).Error; err != nil {
		return res.AuthorityPermissionConfig{}, err
	}
	boundSet := map[uint]bool{}
	for _, id := range bound {
		boundSet[id] = true
	}
	versions := map[uint]uint64{}
	for _, v := range draft.GroupRevisions {
		if _, exists := versions[v.GroupID]; exists {
			return res.AuthorityPermissionConfig{}, errors.New("权限组版本重复")
		}
		versions[v.GroupID] = v.Revision
	}
	for _, id := range permissionIDs(draft.PermissionGroupIDs) {
		group, err := permissionGroup(db, id)
		if err != nil {
			return res.AuthorityPermissionConfig{}, err
		}
		if versions[id] != group.Revision {
			return res.AuthorityPermissionConfig{}, ErrPermissionRevisionConflict
		}
		if !group.Enabled && !boundSet[id] {
			return res.AuthorityPermissionConfig{}, errors.New("不能新增绑定已禁用的权限组")
		}
	}
	config, err := loadAuthorityPermissionConfig(db, draft.AuthorityId, &draft, nil)
	if err != nil {
		return config, err
	}
	if config.ResourceRevision != draft.ResourceRevision {
		return config, ErrPermissionRevisionConflict
	}
	idx, err := permissionIndex(db)
	if err != nil {
		return config, err
	}
	if err = checkPermissionResources(db, actorID, idx, config.Direct); err != nil {
		return config, err
	}
	for _, group := range config.PermissionGroups {
		if group.Enabled {
			if err = checkPermissionResources(db, actorID, idx, group.Resources); err != nil {
				return config, err
			}
		}
	}
	if requireHomepage && !config.DefaultRouterValid {
		return config, errors.New(strings.Join(config.Warnings, "；"))
	}
	return config, nil
}
