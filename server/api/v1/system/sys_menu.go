package system

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	systemReq "github.com/kumo-group/koauth/model/request"
	systemRes "github.com/kumo-group/koauth/model/response"
	"github.com/kumo-group/koauth/model/system"
)

type AuthorityMenuApi struct{}

// GetMenu
// @Tags      AuthorityMenu
// @Summary   获取用户动态路由
// @Security  ApiKeyAuth
// @Produce   application/json
// @Param     data  body      common.Empty                                                  true  "空"
// @Success   200   {object}  common.Response{data=systemRes.SysMenusResponse,msg=string}  "获取用户动态路由,返回包括系统菜单详情列表"
// @Router    /menu/getMenu [post]
func (a *AuthorityMenuApi) GetMenu(c *gin.Context) {
	menus, err := menuService.GetMenuTree(c.Request.Context(), systemReq.GetUserAuthorityId(c))
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	if menus == nil {
		menus = []system.SysMenu{}
	}
	common.OkWithDetailed(systemRes.SysMenusResponse{Menus: menus}, "获取成功", c)
}

// GetBaseMenuTree
// @Tags      AuthorityMenu
// @Summary   获取用户动态路由
// @Security  ApiKeyAuth
// @Produce   application/json
// @Param     data  body      common.Empty                                                      true  "空"
// @Success   200   {object}  common.Response{data=systemRes.SysBaseMenusResponse,msg=string}  "获取用户动态路由,返回包括系统菜单列表"
// @Router    /menu/getBaseMenuTree [post]
func (a *AuthorityMenuApi) GetBaseMenuTree(c *gin.Context) {
	authority := systemReq.GetUserAuthorityId(c)
	menus, err := menuService.GetBaseMenuTree(c.Request.Context(), authority)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	common.OkWithDetailed(systemRes.SysBaseMenusResponse{Menus: menus}, "获取成功", c)
}

// AddMenuAuthority
// @Tags      AuthorityMenu
// @Summary   增加menu和角色关联关系
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.AddMenuAuthorityInfo  true  "角色ID"
// @Success   200   {object}  common.Response{msg=string}   "增加menu和角色关联关系"
// @Router    /menu/addMenuAuthority [post]
func (a *AuthorityMenuApi) AddMenuAuthority(c *gin.Context) {
	var authorityMenu systemReq.AddMenuAuthorityInfo
	err := c.ShouldBindJSON(&authorityMenu)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := common.Verify(authorityMenu, common.AuthorityIdVerify); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	adminAuthorityID := systemReq.GetUserAuthorityId(c)
	if err := menuService.AddMenuAuthority(c.Request.Context(), authorityMenu.Menus, adminAuthorityID, authorityMenu.AuthorityId); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("添加失败!")
		common.FailWithMessage("添加失败", c)
	} else {
		common.OkWithMessage("添加成功", c)
	}
}

// GetMenuAuthority
// @Tags      AuthorityMenu
// @Summary   获取指定角色menu
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      common.GetAuthorityId                                     true  "角色ID"
// @Success   200   {object}  common.Response{data=map[string]interface{},msg=string}  "获取指定角色menu"
// @Router    /menu/getMenuAuthority [post]
func (a *AuthorityMenuApi) GetMenuAuthority(c *gin.Context) {
	var param common.GetAuthorityId
	err := c.ShouldBindJSON(&param)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(param, common.AuthorityIdVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	menus, err := menuService.GetMenuAuthority(c.Request.Context(), &param)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithDetailed(systemRes.SysMenusResponse{Menus: menus}, "获取失败", c)
		return
	}
	common.OkWithDetailed(gin.H{"menus": menus}, "获取成功", c)
}

// AddBaseMenu
// @Tags      Menu
// @Summary   新增菜单
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      system.SysBaseMenu             true  "路由path, 父菜单ID, 路由name, 对应前端文件路径, 排序标记"
// @Success   200   {object}  common.Response{msg=string}  "新增菜单"
// @Router    /menu/addBaseMenu [post]
func (a *AuthorityMenuApi) AddBaseMenu(c *gin.Context) {
	var menu system.SysBaseMenu
	err := c.ShouldBindJSON(&menu)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(menu, common.MenuVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(menu.Meta, common.MenuMetaVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = menuService.AddBaseMenu(c.Request.Context(), menu)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("添加失败!")
		common.FailWithMessage("添加失败："+err.Error(), c)
		return
	}
	common.OkWithMessage("添加成功", c)
}

// DeleteBaseMenu
// @Tags      Menu
// @Summary   删除菜单
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      common.GetById                true  "菜单id"
// @Success   200   {object}  common.Response{msg=string}  "删除菜单"
// @Router    /menu/deleteBaseMenu [post]
func (a *AuthorityMenuApi) DeleteBaseMenu(c *gin.Context) {
	var menu common.GetById
	err := c.ShouldBindJSON(&menu)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(menu, common.IdVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = baseMenuService.DeleteBaseMenu(c.Request.Context(), menu.ID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("删除失败!")
		common.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	common.OkWithMessage("删除成功", c)
}

// UpdateBaseMenu
// @Tags      Menu
// @Summary   更新菜单
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      system.SysBaseMenu             true  "路由path, 父菜单ID, 路由name, 对应前端文件路径, 排序标记"
// @Success   200   {object}  common.Response{msg=string}  "更新菜单"
// @Router    /menu/updateBaseMenu [post]
func (a *AuthorityMenuApi) UpdateBaseMenu(c *gin.Context) {
	var menu system.SysBaseMenu
	err := c.ShouldBindJSON(&menu)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(menu, common.MenuVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(menu.Meta, common.MenuMetaVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = baseMenuService.UpdateBaseMenu(c.Request.Context(), menu)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("更新失败!")
		common.FailWithMessage("更新失败", c)
		return
	}
	common.OkWithMessage("更新成功", c)
}

// GetBaseMenuById
// @Tags      Menu
// @Summary   根据id获取菜单
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      common.GetById                                                   true  "菜单id"
// @Success   200   {object}  common.Response{data=systemRes.SysBaseMenuResponse,msg=string}  "根据id获取菜单,返回包括系统菜单列表"
// @Router    /menu/getBaseMenuById [post]
func (a *AuthorityMenuApi) GetBaseMenuById(c *gin.Context) {
	var idInfo common.GetById
	err := c.ShouldBindJSON(&idInfo)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(idInfo, common.IdVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	menu, err := baseMenuService.GetBaseMenuById(c.Request.Context(), idInfo.ID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	common.OkWithDetailed(systemRes.SysBaseMenuResponse{Menu: menu}, "获取成功", c)
}

// GetMenuRoles
// @Tags      AuthorityMenu
// @Summary   获取指定菜单的直接授权、有效角色及来源
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     menuId  query     uint                                                         true  "菜单ID"
// @Success   200     {object}  common.Response{data=systemRes.PermissionMenuRoles,msg=string}    "获取成功"
// @Router    /menu/getMenuRoles [get]
func (a *AuthorityMenuApi) GetMenuRoles(c *gin.Context) {
	var req systemReq.SetMenuAuthorities
	if err := c.ShouldBindQuery(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if req.MenuId == 0 {
		common.FailWithMessage("菜单ID不能为空", c)
		return
	}
	roles, err := authorityPermissionService.GetDirectMenuRoles(c.Request.Context(), systemReq.GetUserAuthorityId(c), req.MenuId)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败"+err.Error(), c)
		return
	}
	defaultRouterAuthorityIds, err := menuService.GetDefaultRouterAuthorityIds(c.Request.Context(), req.MenuId)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取首页角色失败!")
		common.FailWithMessage("获取失败"+err.Error(), c)
		return
	}
	if defaultRouterAuthorityIds == nil {
		defaultRouterAuthorityIds = []uint{}
	}
	common.OkWithDetailed(systemRes.PermissionMenuRoles{
		PermissionResourceRoles:   roles,
		DefaultRouterAuthorityIDs: defaultRouterAuthorityIds,
	}, "获取成功", c)
}

// SetMenuRoles
// @Tags      AuthorityMenu
// @Summary   更新某菜单的直接授权角色，保留权限组来源
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.SetMenuAuthorities   true  "菜单ID和角色ID列表"
// @Success   200   {object}  common.Response{msg=string}  "设置成功"
// @Router    /menu/setMenuRoles [post]
func (a *AuthorityMenuApi) SetMenuRoles(c *gin.Context) {
	var req systemReq.SetMenuAuthorities
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if req.MenuId == 0 {
		common.FailWithMessage("菜单ID不能为空", c)
		return
	}
	if req.ResourceRevision == "" {
		common.FailWithMessage("资源目录版本不能为空，请重新读取后保存", c)
		return
	}
	if err := menuService.SetMenuAuthorities(c.Request.Context(), systemReq.GetUserAuthorityId(c), req.MenuId, req.AuthorityIds, req.Revisions, req.ResourceRevision); err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithMessage("设置成功", c)
}

// GetMenuList
// @Tags      Menu
// @Summary   分页获取基础menu列表
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      common.PageInfo                                        true  "页码, 每页大小"
// @Success   200   {object}  common.Response{data=common.PageResult,msg=string}  "分页获取基础menu列表,返回包括列表,总数,页码,每页数量"
// @Router    /menu/getMenuList [post]
func (a *AuthorityMenuApi) GetMenuList(c *gin.Context) {
	authorityID := systemReq.GetUserAuthorityId(c)
	menuList, err := menuService.GetInfoList(c.Request.Context(), authorityID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	common.OkWithDetailed(menuList, "获取成功", c)
}
