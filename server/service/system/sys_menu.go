package system

import (
	"context"
	"errors"
	"strconv"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/common"
	systemReq "github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

//@author: [piexlmax](https://github.com/piexlmax)
//@function: getMenuTreeMap
//@description: 获取路由总树map
//@param: authorityId string
//@return: treeMap map[string][]system.SysMenu, err error

type MenuService struct{}

var MenuServiceApp = new(MenuService)

// getMenuTreeMap 按角色生效权限构建路由树：单独授权 ∪ 已绑定且启用的权限组。
// 生效菜单已包含祖先目录与按钮所属菜单，按钮同样取两者的并集。
func (menuService *MenuService) getMenuTreeMap(ctx context.Context, authorityId uint) (treeMap map[uint][]system.SysMenu, err error) {
	treeMap = make(map[uint][]system.SysMenu)
	db := global.KMA_DB.WithContext(ctx)
	effective, err := loadRoleEffective(db, authorityId)
	if err != nil {
		return nil, err
	}
	if len(effective.MenuIDs) == 0 {
		return treeMap, nil
	}

	var baseMenu []system.SysBaseMenu
	if err = db.Where("id in (?)", effective.MenuIDs).Order("sort").Preload("Parameters").Find(&baseMenu).Error; err != nil {
		return nil, err
	}

	var btns []system.SysBaseMenuBtn
	if len(effective.ButtonIDs) > 0 {
		if err = db.Where("id in (?)", effective.ButtonIDs).Find(&btns).Error; err != nil {
			return nil, err
		}
	}
	btnMap := make(map[uint]map[string]uint, len(btns))
	for _, btn := range btns {
		if btnMap[btn.SysBaseMenuID] == nil {
			btnMap[btn.SysBaseMenuID] = make(map[string]uint)
		}
		btnMap[btn.SysBaseMenuID][btn.Name] = authorityId
	}

	for i := range baseMenu {
		menu := system.SysMenu{
			SysBaseMenu: baseMenu[i],
			AuthorityId: authorityId,
			MenuId:      baseMenu[i].ID,
			Parameters:  baseMenu[i].Parameters,
			Btns:        btnMap[baseMenu[i].ID],
		}
		treeMap[menu.ParentId] = append(treeMap[menu.ParentId], menu)
	}
	return treeMap, nil
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetMenuTree
//@description: 获取动态菜单树
//@param: authorityId string
//@return: menus []system.SysMenu, err error

func (menuService *MenuService) GetMenuTree(ctx context.Context, authorityId uint) (menus []system.SysMenu, err error) {
	menuTree, err := menuService.getMenuTreeMap(ctx, authorityId)
	menus = menuTree[0]
	for i := 0; i < len(menus); i++ {
		err = menuService.getChildrenList(&menus[i], menuTree)
	}
	return menus, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: getChildrenList
//@description: 获取子菜单
//@param: menu *model.SysMenu, treeMap map[string][]model.SysMenu
//@return: err error

func (menuService *MenuService) getChildrenList(menu *system.SysMenu, treeMap map[uint][]system.SysMenu) (err error) {
	menu.Children = treeMap[menu.MenuId]
	for i := 0; i < len(menu.Children); i++ {
		err = menuService.getChildrenList(&menu.Children[i], treeMap)
	}
	return err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetInfoList
//@description: 获取路由分页
//@return: list interface{}, total int64,err error

func (menuService *MenuService) GetInfoList(ctx context.Context, authorityID uint) (list interface{}, err error) {
	var menuList []system.SysBaseMenu
	treeMap, err := menuService.getBaseMenuTreeMap(ctx, authorityID)
	menuList = treeMap[0]
	for i := 0; i < len(menuList); i++ {
		err = menuService.getBaseChildrenList(&menuList[i], treeMap)
	}
	return menuList, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: getBaseChildrenList
//@description: 获取菜单的子菜单
//@param: menu *model.SysBaseMenu, treeMap map[string][]model.SysBaseMenu
//@return: err error

func (menuService *MenuService) getBaseChildrenList(menu *system.SysBaseMenu, treeMap map[uint][]system.SysBaseMenu) (err error) {
	menu.Children = treeMap[menu.ID]
	for i := 0; i < len(menu.Children); i++ {
		err = menuService.getBaseChildrenList(&menu.Children[i], treeMap)
	}
	return err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: AddBaseMenu
//@description: 添加基础路由
//@param: menu model.SysBaseMenu
//@return: error

func (menuService *MenuService) AddBaseMenu(ctx context.Context, menu system.SysBaseMenu) error {
	var roles []uint
	if menu.ParentId != 0 {
		var err error
		roles, err = menuService.GetAuthoritiesByMenuId(ctx, menu.ParentId)
		if err != nil {
			return err
		}
	}
	return system.WithPermissionPublication(roles, func() error {
		return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := LockPermissionSourceMutation(ctx, tx); err != nil {
				return err
			}
			var rolesErr error
			roles, rolesErr = permissionMenuRolesTx(ctx, tx, []uint{menu.ParentId})
			if rolesErr != nil {
				return rolesErr
			}
			var count int64
			if err := tx.Model(&system.SysBaseMenu{}).Where("name = ?", menu.Name).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				return errors.New("存在重复name，请修改name")
			}
			if menu.ParentId != 0 {
				if err := prepareMenuBranch(ctx, tx, menu.ParentId); err != nil {
					return err
				}
			}
			if err := tx.Create(&menu).Error; err != nil {
				return err
			}
			return bumpAuthorityRevisions(ctx, tx, roles)
		})
	})
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: getBaseMenuTreeMap
//@description: 获取路由总树map
//@return: treeMap map[string][]system.SysBaseMenu, err error

func (menuService *MenuService) getBaseMenuTreeMap(ctx context.Context, authorityID uint) (treeMap map[uint][]system.SysBaseMenu, err error) {
	parentAuthorityID, err := AuthorityServiceApp.GetParentAuthorityID(ctx, authorityID)
	if err != nil {
		return nil, err
	}

	var allMenus []system.SysBaseMenu
	treeMap = make(map[uint][]system.SysBaseMenu)
	db := global.KMA_DB.WithContext(ctx).Order("sort").Preload("MenuBtn").Preload("Parameters")

	// 当开启了严格的树角色并且父角色不为0时需要进行菜单筛选。
	// 筛选依据是角色生效菜单，操作者通过权限组获得的菜单同样可以继续下放。
	if global.KMA_CONFIG.System.UseStrictAuth && parentAuthorityID != 0 {
		effective, effectiveErr := loadRoleEffective(global.KMA_DB.WithContext(ctx), authorityID)
		if effectiveErr != nil {
			return nil, effectiveErr
		}
		db = db.Where("id in (?)", effective.MenuIDs)
	}

	err = db.Find(&allMenus).Error
	for _, v := range allMenus {
		treeMap[v.ParentId] = append(treeMap[v.ParentId], v)
	}
	return treeMap, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetBaseMenuTree
//@description: 获取基础路由树
//@return: menus []system.SysBaseMenu, err error

func (menuService *MenuService) GetBaseMenuTree(ctx context.Context, authorityID uint) (menus []system.SysBaseMenu, err error) {
	treeMap, err := menuService.getBaseMenuTreeMap(ctx, authorityID)
	menus = treeMap[0]
	for i := 0; i < len(menus); i++ {
		err = menuService.getBaseChildrenList(&menus[i], treeMap)
	}
	return menus, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: AddMenuAuthority
//@description: 为角色增加menu树
//@param: menus []model.SysBaseMenu, authorityId string
//@return: err error

func (menuService *MenuService) AddMenuAuthority(ctx context.Context, menus []system.SysBaseMenu, adminAuthorityID, authorityId uint) error {
	ids := make([]uint, 0, len(menus))
	for _, menu := range menus {
		ids = append(ids, menu.ID)
	}
	return AuthorityPermissionServiceApp.SetDirectMenus(ctx, adminAuthorityID, authorityId, ids)
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetMenuAuthority
//@description: 查看当前角色树
//@param: info *request.GetAuthorityId
//@return: menus []system.SysMenu, err error

func (menuService *MenuService) GetMenuAuthority(ctx context.Context, info *common.GetAuthorityId) (menus []system.SysMenu, err error) {
	var baseMenu []system.SysBaseMenu
	var SysAuthorityMenus []system.SysAuthorityMenu
	err = global.KMA_DB.WithContext(ctx).Where("sys_authority_authority_id = ?", info.AuthorityId).Find(&SysAuthorityMenus).Error
	if err != nil {
		return
	}

	var MenuIds []string

	for i := range SysAuthorityMenus {
		MenuIds = append(MenuIds, SysAuthorityMenus[i].MenuId)
	}

	err = global.KMA_DB.WithContext(ctx).Where("id in (?) ", MenuIds).Order("sort").Find(&baseMenu).Error

	for i := range baseMenu {
		menus = append(menus, system.SysMenu{
			SysBaseMenu: baseMenu[i],
			AuthorityId: info.AuthorityId,
			MenuId:      baseMenu[i].ID,
			Parameters:  baseMenu[i].Parameters,
		})
	}
	return menus, err
}

// GetAuthoritiesByMenuId 获取拥有指定菜单的所有角色ID
func (menuService *MenuService) GetAuthoritiesByMenuId(ctx context.Context, menuId uint) (authorityIds []uint, err error) {
	var records []system.SysAuthorityMenu
	err = global.KMA_DB.WithContext(ctx).Where("sys_base_menu_id = ?", menuId).Find(&records).Error
	if err != nil {
		return nil, err
	}
	for _, r := range records {
		id, e := strconv.Atoi(r.AuthorityId)
		if e == nil {
			authorityIds = append(authorityIds, uint(id))
		}
	}
	return authorityIds, nil
}

// GetDefaultRouterAuthorityIds 获取将指定菜单设为首页的角色ID列表
func (menuService *MenuService) GetDefaultRouterAuthorityIds(ctx context.Context, menuId uint) (authorityIds []uint, err error) {
	var menu system.SysBaseMenu
	err = global.KMA_DB.WithContext(ctx).First(&menu, menuId).Error
	if err != nil {
		return nil, err
	}
	var authorities []system.SysAuthority
	err = global.KMA_DB.WithContext(ctx).Where("default_router = ?", menu.Name).Find(&authorities).Error
	if err != nil {
		return nil, err
	}
	for _, auth := range authorities {
		authorityIds = append(authorityIds, auth.AuthorityId)
	}
	return authorityIds, nil
}

// SetMenuAuthorities 全量覆盖某菜单关联的角色列表
func (menuService *MenuService) SetMenuAuthorities(ctx context.Context, actorID, menuId uint, authorityIds []uint, revisions []systemReq.AuthorityPermissionRevision, resourceRevisions ...string) error {
	return AuthorityPermissionServiceApp.SetDirectMenuRoles(ctx, actorID, menuId, authorityIds, revisions, resourceRevisions...)
}

// UserAuthorityDefaultRouter 用户角色默认路由检查
//
//	Author [SliverHorn](https://github.com/SliverHorn)
func (menuService *MenuService) UserAuthorityDefaultRouter(ctx context.Context, user *system.SysUser) {
	effective, err := loadRoleEffective(global.KMA_DB.WithContext(ctx), user.AuthorityId)
	if err != nil {
		return
	}
	var am system.SysBaseMenu
	err = global.KMA_DB.WithContext(ctx).First(&am, "name = ? and id in (?)", user.Authority.DefaultRouter, effective.MenuIDs).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		user.Authority.DefaultRouter = "404"
	}
}
