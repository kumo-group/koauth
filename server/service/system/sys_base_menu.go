package system

import (
	"context"
	"errors"
	"strconv"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

type BaseMenuService struct{}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: DeleteBaseMenu
//@description: 删除基础路由
//@param: id float64
//@return: err error

var BaseMenuServiceApp = new(BaseMenuService)

func (baseMenuService *BaseMenuService) DeleteBaseMenu(ctx context.Context, id int) error {
	if id <= 0 {
		return errors.New("菜单ID不合法")
	}
	roles, err := MenuServiceApp.GetAuthoritiesByMenuId(ctx, uint(id))
	if err != nil {
		return err
	}
	return system.WithPermissionPublication(roles, func() error {
		return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			var rolesErr error
			roles, rolesErr = permissionMenuRolesTx(ctx, tx, []uint{uint(id)})
			if rolesErr != nil {
				return rolesErr
			}
			var menu system.SysBaseMenu
			if err := tx.First(&menu, id).Error; err != nil {
				return err
			}
			var count int64
			if err := tx.Model(&system.SysBaseMenu{}).Where("parent_id = ?", id).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				return errors.New("此菜单存在子菜单不可删除")
			}
			if err := tx.Model(&system.SysAuthority{}).Where("default_router = ?", menu.Name).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				return errors.New("此菜单有角色正在作为首页，不可删除")
			}
			if err := EnsurePermissionResourcesUnreferenced(ctx, tx, "menu", []uint{uint(id)}); err != nil {
				return err
			}
			var buttons []uint
			if err := tx.Model(&system.SysBaseMenuBtn{}).Where("sys_base_menu_id = ?", id).Pluck("id", &buttons).Error; err != nil {
				return err
			}
			if err := EnsurePermissionResourcesUnreferenced(ctx, tx, "button", buttons); err != nil {
				return err
			}
			deletes := []struct {
				model     interface{}
				condition string
			}{
				{&system.SysBaseMenuParameter{}, "sys_base_menu_id = ?"},
				{&system.SysBaseMenuBtn{}, "sys_base_menu_id = ?"},
				{&system.SysAuthorityBtn{}, "sys_menu_id = ?"},
				{&system.SysAuthorityMenu{}, "sys_base_menu_id = ?"},
			}
			for _, deletion := range deletes {
				if err := tx.Where(deletion.condition, id).Delete(deletion.model).Error; err != nil {
					return err
				}
			}
			if err := tx.Delete(&menu).Error; err != nil {
				return err
			}
			return bumpAuthorityRevisions(ctx, tx, roles)
		})
	})
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: UpdateBaseMenu
//@description: 更新路由
//@param: menu model.SysBaseMenu
//@return: err error

func (baseMenuService *BaseMenuService) UpdateBaseMenu(ctx context.Context, menu system.SysBaseMenu) error {
	roles, err := MenuServiceApp.GetAuthoritiesByMenuId(ctx, menu.ID)
	if err != nil {
		return err
	}
	// A move may also change the new parent's navigation-only assignments.
	if menu.ParentId != 0 {
		parentRoles, err := MenuServiceApp.GetAuthoritiesByMenuId(ctx, menu.ParentId)
		if err != nil {
			return err
		}
		roles = uniquePermissionIDs(append(roles, parentRoles...))
	}
	return system.WithPermissionPublication(roles, func() error {
		return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			var rolesErr error
			roles, rolesErr = permissionMenuRolesTx(ctx, tx, []uint{menu.ID, menu.ParentId})
			if rolesErr != nil {
				return rolesErr
			}
			var oldMenu system.SysBaseMenu
			if err := tx.First(&oldMenu, menu.ID).Error; err != nil {
				return err
			}
			oldName := oldMenu.Name
			menuMeaningChanged := oldMenu.Name != menu.Name || oldMenu.ParentId != menu.ParentId || oldMenu.Path != menu.Path || oldMenu.Component != menu.Component || oldMenu.Hidden != menu.Hidden
			var oldButtons []system.SysBaseMenuBtn
			if err := tx.Where("sys_base_menu_id = ?", menu.ID).Find(&oldButtons).Error; err != nil {
				return err
			}
			oldButtonNames := map[uint]string{}
			for _, b := range oldButtons {
				oldButtonNames[b.ID] = b.Name
			}
			var changedButtons []uint
			for _, b := range menu.MenuBtn {
				if b.ID != 0 && oldButtonNames[b.ID] != b.Name {
					changedButtons = append(changedButtons, b.ID)
				}
			}
			if err := validateMenuParent(tx, menu.ID, menu.ParentId); err != nil {
				return err
			}
			if oldMenu.ParentId != menu.ParentId && menu.ParentId != 0 {
				if err := prepareMenuBranch(ctx, tx, menu.ParentId); err != nil {
					return err
				}
			}
			var duplicate int64
			if err := tx.Model(&system.SysBaseMenu{}).Where("id <> ? AND name = ?", menu.ID, menu.Name).Count(&duplicate).Error; err != nil {
				return err
			}
			if duplicate != 0 {
				return errors.New("存在相同name修改失败")
			}
			var affectedMenus []uint
			if menuMeaningChanged {
				var err error
				affectedMenus, err = permissionMenuSubtree(tx, menu.ID)
				if err != nil {
					return err
				}
				var subtreeButtons []uint
				if err := tx.Model(&system.SysBaseMenuBtn{}).Where("sys_base_menu_id IN ?", affectedMenus).Pluck("id", &subtreeButtons).Error; err != nil {
					return err
				}
				changedButtons = append(changedButtons, subtreeButtons...)
			}
			if err := bumpPermissionResourceGroups(ctx, tx, nil, affectedMenus, changedButtons); err != nil {
				return err
			}
			if err := updateMenuButtons(ctx, tx, menu.ID, menu.MenuBtn); err != nil {
				return err
			}
			if err := tx.Unscoped().Delete(&system.SysBaseMenuParameter{}, "sys_base_menu_id = ?", menu.ID).Error; err != nil {
				return err
			}
			for i := range menu.Parameters {
				menu.Parameters[i].SysBaseMenuID = menu.ID
			}
			if len(menu.Parameters) > 0 {
				if err := tx.Create(&menu.Parameters).Error; err != nil {
					return err
				}
			}
			updates := map[string]interface{}{
				"keep_alive": menu.KeepAlive, "transition_type": menu.TransitionType, "badge": menu.Badge,
				"badge_type": menu.BadgeType, "badge_dot": menu.BadgeDot, "close_tab": menu.CloseTab,
				"default_menu": menu.DefaultMenu, "parent_id": menu.ParentId, "path": menu.Path, "name": menu.Name,
				"hidden": menu.Hidden, "component": menu.Component, "title": menu.Title,
				"active_name": menu.ActiveName, "icon": menu.Icon, "sort": menu.Sort,
			}
			if err := tx.Model(&oldMenu).Updates(updates).Error; err != nil {
				return err
			}
			if oldName != menu.Name {
				if err := tx.Model(&system.SysAuthority{}).Where("default_router = ?", oldName).Update("default_router", menu.Name).Error; err != nil {
					return err
				}
			}
			if !menuMeaningChanged && len(changedButtons) == 0 {
				return nil
			}
			return bumpPermissionAffectedRoles(ctx, tx, roles, nil, affectedMenus, changedButtons)
		})
	})
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetBaseMenuById
//@description: 返回当前选中menu
//@param: id float64
//@return: menu system.SysBaseMenu, err error

func (baseMenuService *BaseMenuService) GetBaseMenuById(ctx context.Context, id int) (menu system.SysBaseMenu, err error) {
	err = global.KMA_DB.WithContext(ctx).Preload("MenuBtn").Preload("Parameters").Where("id = ?", id).First(&menu).Error
	return
}

func validateMenuParent(tx *gorm.DB, menuID, parentID uint) error {
	seen := map[uint]bool{}
	for id := parentID; id != 0; {
		if id == menuID || seen[id] {
			return errors.New("菜单父子关系形成循环")
		}
		seen[id] = true
		var parent system.SysBaseMenu
		if err := tx.First(&parent, id).Error; err != nil {
			return errors.New("父菜单不存在")
		}
		id = parent.ParentId
	}
	return nil
}

// prepareMenuBranch handles the existing leaf-to-directory transition without
// silently editing group definitions. A group reference must be resolved first.
func prepareMenuBranch(ctx context.Context, tx *gorm.DB, parentID uint) error {
	var count int64
	if err := tx.Model(&system.SysBaseMenu{}).Where("parent_id = ?", parentID).Count(&count).Error; err != nil {
		return err
	}
	if count != 0 {
		return nil
	}
	var parent system.SysBaseMenu
	if err := tx.First(&parent, parentID).Error; err != nil {
		return err
	}
	if err := tx.Model(&system.SysAuthority{}).Where("default_router = ?", parent.Name).Count(&count).Error; err != nil {
		return err
	}
	if count != 0 {
		return errors.New("父菜单已被角色用作首页，请先调整首页")
	}
	if err := EnsurePermissionResourcesUnreferenced(ctx, tx, "menu", []uint{parentID}); err != nil {
		return err
	}
	return tx.Delete(&system.SysAuthorityMenu{}, "sys_base_menu_id = ?", parentID).Error
}

func updateMenuButtons(ctx context.Context, tx *gorm.DB, menuID uint, buttons []system.SysBaseMenuBtn) error {
	var old []system.SysBaseMenuBtn
	if err := tx.Where("sys_base_menu_id = ?", menuID).Find(&old).Error; err != nil {
		return err
	}
	oldIDs := make(map[uint]bool, len(old))
	for _, button := range old {
		oldIDs[button.ID] = true
	}
	kept := make(map[uint]bool)
	names := make(map[string]bool)
	for _, button := range buttons {
		if button.Name == "" || names[button.Name] {
			return errors.New("按钮名称不能为空或重复")
		}
		names[button.Name] = true
		if button.ID != 0 {
			if !oldIDs[button.ID] || kept[button.ID] {
				return errors.New("按钮不属于当前菜单或重复提交")
			}
			kept[button.ID] = true
		}
	}
	var removed []uint
	for _, button := range old {
		if !kept[button.ID] {
			removed = append(removed, button.ID)
		}
	}
	if len(removed) > 0 {
		if err := EnsurePermissionResourcesUnreferenced(ctx, tx, "button", removed); err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&system.SysAuthorityBtn{}).Where("sys_base_menu_btn_id in ?", removed).Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return errors.New("此按钮正在被使用无法删除")
		}
		if err := tx.Delete(&system.SysBaseMenuBtn{}, "id in ?", removed).Error; err != nil {
			return err
		}
	}
	for _, button := range buttons {
		if button.ID == 0 {
			fresh := system.SysBaseMenuBtn{Name: button.Name, Desc: button.Desc, SysBaseMenuID: menuID}
			if err := tx.Create(&fresh).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Model(&system.SysBaseMenuBtn{}).Where("id = ? AND sys_base_menu_id = ?", button.ID, menuID).
				Updates(map[string]interface{}{"name": button.Name, "desc": button.Desc}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func permissionMenuRolesTx(ctx context.Context, tx *gorm.DB, menuIDs []uint) ([]uint, error) {
	var values []string
	if err := tx.WithContext(ctx).Model(&system.SysAuthorityMenu{}).Where("sys_base_menu_id in ?", menuIDs).Pluck("sys_authority_authority_id", &values).Error; err != nil {
		return nil, err
	}
	var roles []uint
	for _, value := range values {
		id, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return nil, errors.New("菜单有效授权包含非法角色ID")
		}
		roles = append(roles, uint(id))
	}
	return uniquePermissionIDs(roles), nil
}
