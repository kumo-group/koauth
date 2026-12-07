package system

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	adapter "github.com/casbin/gorm-adapter/v3"
	req "github.com/kumo-group/koauth/model/request"
	model "github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// PermissionSourceModels 返回权限引擎需要的表。角色单独授权沿用旧三表
// （casbin_rule / sys_authority_menus / sys_authority_btns），这里只登记
// 并发锁、bootstrap 标记与权限组相关表。
func PermissionSourceModels() []any {
	return []any{
		&model.SysPermissionMutationLock{},
		&model.SysPermissionMetadataSeed{},
		&model.SysPermissionGroup{},
		&model.SysPermissionGroupAPI{},
		&model.SysPermissionGroupMenu{},
		&model.SysPermissionGroupButton{},
		&model.SysAuthorityPermissionGroup{},
	}
}

// LockPermissionSourceMutation must be the first operation in permission or
// resource-metadata write transactions, including compatibility entry points.
func LockPermissionSourceMutation(ctx context.Context, db *gorm.DB) error {
	db = db.WithContext(ctx)
	row := model.SysPermissionMutationLock{ID: 1}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
		return err
	}
	return db.Model(&row).Where("id = ?", 1).UpdateColumn("id", gorm.Expr("id")).Error
}

// individualPermissionResources 读取角色自己的授权，不含任何权限组贡献。
func individualPermissionResources(db *gorm.DB, roleID uint) (req.PermissionResources, error) {
	r := emptyPermissionResources()
	idx, err := permissionIndex(db)
	if err != nil {
		return r, err
	}
	registered := make(map[string]uint, len(idx.apis))
	for _, api := range idx.apis {
		registered[permissionAPIKey(req.CasbinInfo{Path: api.Path, Method: api.Method})] = api.ID
	}
	var rules []adapter.CasbinRule
	if err := db.Where("ptype = ? AND v0 = ?", "p", strconv.FormatUint(uint64(roleID), 10)).Find(&rules).Error; err != nil {
		return r, err
	}
	for _, rule := range rules {
		key := permissionAPIKey(req.CasbinInfo{Path: rule.V1, Method: rule.V2})
		if id := registered[key]; id != 0 {
			r.APIIDs = append(r.APIIDs, id)
		} else {
			r.LegacyAPIs = append(r.LegacyAPIs, req.CasbinInfo{Path: rule.V1, Method: rule.V2})
		}
	}
	var menuValues []string
	if err := db.Model(&model.SysAuthorityMenu{}).Where("sys_authority_authority_id = ?", roleID).Pluck("sys_base_menu_id", &menuValues).Error; err != nil {
		return r, err
	}
	for _, value := range menuValues {
		id, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return r, fmt.Errorf("角色 %d 的菜单授权包含非法菜单ID %q", roleID, value)
		}
		r.MenuIDs = append(r.MenuIDs, uint(id))
	}
	if err := db.Model(&model.SysAuthorityBtn{}).Where("authority_id = ?", roleID).Pluck("sys_base_menu_btn_id", &r.ButtonIDs).Error; err != nil {
		return r, err
	}
	return normalizePermissionResources(r), nil
}

// closeGrantMenuAncestors 把直接授权补成闭合集合：按钮带入所属菜单，
// 菜单带入全部祖先目录。按钮要挂在所属菜单上、子菜单要有祖先目录才能
// 进入运行时路由树，写库前统一补齐才不会留下“只有按钮”的半个授权。
// 权限组仍按用户勾选保存，其导航依赖继续由读取侧的派生来源补齐。
func closeGrantMenuAncestors(idx permissionCatalogIndex, menuIDs, buttonIDs []uint) []uint {
	closed := make(map[uint]struct{}, len(menuIDs)+len(buttonIDs))
	addMenu := func(id uint) {
		for id != 0 {
			if _, ok := idx.menus[id]; !ok {
				return
			}
			if _, ok := closed[id]; ok {
				return
			}
			closed[id] = struct{}{}
			id = idx.menus[id].ParentId
		}
	}
	for _, id := range permissionIDs(menuIDs) {
		addMenu(id)
	}
	for _, id := range permissionIDs(buttonIDs) {
		if button, ok := idx.buttons[id]; ok {
			addMenu(button.SysBaseMenuID)
		}
	}
	ids := make([]uint, 0, len(closed))
	for id := range closed {
		ids = append(ids, id)
	}
	return permissionIDs(ids)
}

// storeIndividualPermissionResources 全量覆盖角色自己的授权，只写旧三表。
func storeIndividualPermissionResources(db *gorm.DB, roleID uint, resources req.PermissionResources) error {
	resources = normalizePermissionResources(resources)
	idx, err := permissionIndex(db)
	if err != nil {
		return err
	}
	resources.MenuIDs = closeGrantMenuAncestors(idx, resources.MenuIDs, resources.ButtonIDs)
	if err = db.Where("ptype = ? AND v0 = ?", "p", strconv.FormatUint(uint64(roleID), 10)).Delete(&adapter.CasbinRule{}).Error; err != nil {
		return err
	}
	if err = db.Where("sys_authority_authority_id = ?", roleID).Delete(&model.SysAuthorityMenu{}).Error; err != nil {
		return err
	}
	if err = db.Where("authority_id = ?", roleID).Delete(&model.SysAuthorityBtn{}).Error; err != nil {
		return err
	}

	owner := strconv.FormatUint(uint64(roleID), 10)
	seen := map[string]bool{}
	insertPolicy := func(path, method string) error {
		key := permissionAPIKey(req.CasbinInfo{Path: path, Method: method})
		if seen[key] {
			return nil
		}
		seen[key] = true
		return db.Create(&adapter.CasbinRule{Ptype: "p", V0: owner, V1: path, V2: method}).Error
	}
	for _, id := range resources.APIIDs {
		api, ok := idx.apis[id]
		if !ok {
			return fmt.Errorf("API %d 不存在或已删除", id)
		}
		if err := insertPolicy(api.Path, api.Method); err != nil {
			return err
		}
	}
	for _, api := range resources.LegacyAPIs {
		if api.Path == "" || api.Method == "" {
			return errors.New("历史API路径和方法不能为空")
		}
		if err := insertPolicy(api.Path, api.Method); err != nil {
			return err
		}
	}
	for _, id := range resources.MenuIDs {
		if _, ok := idx.menus[id]; !ok {
			return fmt.Errorf("菜单 %d 不存在或已删除", id)
		}
		row := model.SysAuthorityMenu{MenuId: strconv.FormatUint(uint64(id), 10), AuthorityId: owner}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	}
	for _, id := range resources.ButtonIDs {
		button, ok := idx.buttons[id]
		if !ok {
			return fmt.Errorf("按钮 %d 不存在或已删除", id)
		}
		row := model.SysAuthorityBtn{AuthorityId: roleID, SysMenuID: button.SysBaseMenuID, SysBaseMenuBtnID: id}
		if err := db.Omit("SysBaseMenuBtn").Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

// EnsureRoleIndividualGrants 幂等补齐角色自己的授权，返回是否新增了记录。
// bootstrap 种子用它把内置资源授予超级管理员，不会覆盖管理员后来的撤销。
func EnsureRoleIndividualGrants(ctx context.Context, db *gorm.DB, roleID uint, apiIDs, menuIDs, buttonIDs []uint) (bool, error) {
	db = db.WithContext(ctx)
	current, err := individualPermissionResources(db, roleID)
	if err != nil {
		return false, err
	}
	idx, err := permissionIndex(db)
	if err != nil {
		return false, err
	}
	// 种子与补齐入口同样要闭合：插件默认补权只登记按钮时，
	// 所属菜单与祖先目录在这里一并写入。
	menuIDs = closeGrantMenuAncestors(idx, menuIDs, buttonIDs)
	apiSet := map[string]bool{}
	for _, id := range current.APIIDs {
		if api, ok := idx.apis[id]; ok {
			apiSet[permissionAPIKey(req.CasbinInfo{Path: api.Path, Method: api.Method})] = true
		}
	}
	for _, api := range current.LegacyAPIs {
		apiSet[permissionAPIKey(api)] = true
	}
	menuSet := map[uint]bool{}
	for _, id := range current.MenuIDs {
		menuSet[id] = true
	}
	buttonSet := map[uint]bool{}
	for _, id := range current.ButtonIDs {
		buttonSet[id] = true
	}

	changed := false
	owner := strconv.FormatUint(uint64(roleID), 10)
	for _, id := range permissionIDs(apiIDs) {
		api, ok := idx.apis[id]
		if !ok {
			continue
		}
		key := permissionAPIKey(req.CasbinInfo{Path: api.Path, Method: api.Method})
		if apiSet[key] {
			continue
		}
		apiSet[key] = true
		changed = true
		if err := db.Create(&adapter.CasbinRule{Ptype: "p", V0: owner, V1: api.Path, V2: api.Method}).Error; err != nil {
			return false, err
		}
	}
	for _, id := range permissionIDs(menuIDs) {
		if menuSet[id] {
			continue
		}
		if _, ok := idx.menus[id]; !ok {
			continue
		}
		menuSet[id] = true
		changed = true
		row := model.SysAuthorityMenu{MenuId: strconv.FormatUint(uint64(id), 10), AuthorityId: owner}
		if err := db.Create(&row).Error; err != nil {
			return false, err
		}
	}
	for _, id := range permissionIDs(buttonIDs) {
		if buttonSet[id] {
			continue
		}
		button, ok := idx.buttons[id]
		if !ok {
			continue
		}
		buttonSet[id] = true
		changed = true
		row := model.SysAuthorityBtn{AuthorityId: roleID, SysMenuID: button.SysBaseMenuID, SysBaseMenuBtnID: id}
		if err := db.Omit("SysBaseMenuBtn").Create(&row).Error; err != nil {
			return false, err
		}
	}
	return changed, nil
}

// storeGroupPermissionResources 全量覆盖权限组资源。权限组刻意允许只含按钮，
// 导航依赖由读取侧的派生来源补齐，因此这里不做上游闭包。
func storeGroupPermissionResources(db *gorm.DB, groupID uint, r req.PermissionResources) error {
	r = normalizePermissionResources(r)
	for _, table := range []any{&model.SysPermissionGroupAPI{}, &model.SysPermissionGroupMenu{}, &model.SysPermissionGroupButton{}} {
		if err := db.Where("permission_group_id = ?", groupID).Delete(table).Error; err != nil {
			return err
		}
	}
	for _, id := range r.APIIDs {
		row := model.SysPermissionGroupAPI{PermissionGroupID: groupID, APIID: id}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	}
	for _, id := range r.MenuIDs {
		row := model.SysPermissionGroupMenu{PermissionGroupID: groupID, MenuID: id}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	}
	for _, id := range r.ButtonIDs {
		row := model.SysPermissionGroupButton{PermissionGroupID: groupID, ButtonID: id}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func storeAuthorityGroupBindings(db *gorm.DB, roleID uint, ids []uint) error {
	var old []uint
	if err := db.Model(&model.SysAuthorityPermissionGroup{}).Where("authority_id = ?", roleID).Pluck("permission_group_id", &old).Error; err != nil {
		return err
	}
	oldSet, newSet := map[uint]bool{}, map[uint]bool{}
	for _, id := range old {
		oldSet[id] = true
	}
	for _, id := range permissionIDs(ids) {
		newSet[id] = true
	}
	for _, id := range permissionIDs(append(append([]uint{}, old...), ids...)) {
		if _, err := permissionGroup(db, id); err != nil {
			return err
		}
		if oldSet[id] != newSet[id] {
			if err := db.Model(&model.SysPermissionGroup{}).Where("id = ?", id).UpdateColumn("binding_revision", gorm.Expr("binding_revision + 1")).Error; err != nil {
				return err
			}
		}
	}
	if err := db.Where("authority_id = ?", roleID).Delete(&model.SysAuthorityPermissionGroup{}).Error; err != nil {
		return err
	}
	for _, id := range permissionIDs(ids) {
		row := model.SysAuthorityPermissionGroup{AuthorityId: roleID, PermissionGroupID: id}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

// BumpAuthorityPermissionRevisions 递增角色权限版本，供启动种子与资源变更使用。
func BumpAuthorityPermissionRevisions(ctx context.Context, db *gorm.DB, ids []uint) error {
	return bumpAuthorityRevisions(ctx, db, ids)
}

// bumpAuthorityRevisions 在同一事务内提升角色权限版本，供其他实例与前端刷新。
func bumpAuthorityRevisions(ctx context.Context, db *gorm.DB, ids []uint) error {
	ids = permissionIDs(ids)
	if len(ids) == 0 {
		return nil
	}
	return db.WithContext(ctx).Model(&model.SysAuthority{}).
		Where("authority_id IN ?", ids).
		UpdateColumn("permission_revision", gorm.Expr("permission_revision + 1")).Error
}

func CopyRolePermissionSources(ctx context.Context, db *gorm.DB, oldID, newID uint) error {
	db = db.WithContext(ctx)
	individual, err := individualPermissionResources(db, oldID)
	if err != nil {
		return err
	}
	if err = storeIndividualPermissionResources(db, newID, individual); err != nil {
		return err
	}
	var bound []uint
	if err = db.Model(&model.SysAuthorityPermissionGroup{}).Where("authority_id = ?", oldID).Pluck("permission_group_id", &bound).Error; err != nil {
		return err
	}
	return storeAuthorityGroupBindings(db, newID, bound)
}

func DeleteRolePermissionSources(ctx context.Context, db *gorm.DB, id uint) error {
	db = db.WithContext(ctx)
	return storeAuthorityGroupBindings(db, id, nil)
}

// ValidateRolePermissionSources validates an already written source draft inside a caller-owned transaction.
func ValidateRolePermissionSources(ctx context.Context, db *gorm.DB, actorID, roleID uint) error {
	db = db.WithContext(ctx)
	if err := permissionCheckRole(db, actorID, roleID); err != nil {
		return err
	}
	config, err := loadAuthorityPermissionConfig(db, roleID, nil, nil)
	if err != nil {
		return err
	}
	idx, err := permissionIndex(db)
	if err != nil {
		return err
	}
	if err = checkPermissionResources(db, actorID, idx, config.Direct); err != nil {
		return err
	}
	for _, group := range config.PermissionGroups {
		if group.Enabled {
			if err = checkPermissionResources(db, actorID, idx, group.Resources); err != nil {
				return err
			}
		}
	}
	if !config.DefaultRouterValid {
		return errors.New(joinPermissionWarnings(config.Warnings))
	}
	return nil
}

func joinPermissionWarnings(warnings []string) string {
	if len(warnings) == 0 {
		return "默认首页无效"
	}
	result := warnings[0]
	for _, warning := range warnings[1:] {
		result += "；" + warning
	}
	return result
}

// EnsurePermissionResourcesUnreferenced 校验资源未被任何权限组引用。
func EnsurePermissionResourcesUnreferenced(ctx context.Context, db *gorm.DB, kind string, ids []uint) error {
	db = db.WithContext(ctx)
	ids = permissionIDs(ids)
	if len(ids) == 0 {
		return nil
	}
	var table any
	var column string
	switch kind {
	case "api":
		table, column = &model.SysPermissionGroupAPI{}, "api_id"
	case "menu":
		table, column = &model.SysPermissionGroupMenu{}, "menu_id"
	case "button":
		table, column = &model.SysPermissionGroupButton{}, "button_id"
	default:
		return fmt.Errorf("未知权限资源类型 %s", kind)
	}
	var count int64
	if err := db.Model(table).Where(column+" IN ?", ids).Count(&count).Error; err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("%s资源被权限组引用，请先调整权限组", kind)
	}
	return nil
}
