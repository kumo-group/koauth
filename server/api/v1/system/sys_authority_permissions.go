package system

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/request"
	systemRes "github.com/kumo-group/koauth/model/response"
)

type AuthorityPermissionApi struct{}

// Catalog
// @Tags AuthorityPermission
// @Summary 获取可授权API、菜单及按钮目录
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} common.Response{data=systemRes.PermissionCatalog,msg=string}
// @Router /authorityPermission/catalog [post]
func (a *AuthorityPermissionApi) Catalog(c *gin.Context) {
	catalog, err := authorityPermissionService.Catalog(c.Request.Context(), request.GetUserAuthorityId(c))
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(catalog, "获取成功", c)
}

// Get
// @Tags AuthorityPermission
// @Summary 获取角色权限来源与有效并集
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.AuthorityPermissionSave true "角色ID"
// @Success 200 {object} common.Response{data=systemRes.AuthorityPermissionConfig,msg=string}
// @Router /authorityPermission/get [post]
func (a *AuthorityPermissionApi) Get(c *gin.Context) {
	var req request.AuthorityPermissionSave
	if !bindPermissionAuthorityID(c, &req) {
		return
	}
	var config systemRes.AuthorityPermissionConfig
	config, err := authorityPermissionService.Get(c.Request.Context(), request.GetUserAuthorityId(c), req.AuthorityId)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(config, "获取成功", c)
}

// Preview
// @Tags AuthorityPermission
// @Summary 预览角色权限并集
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.AuthorityPermissionSave true "角色授权草稿"
// @Success 200 {object} common.Response{data=systemRes.AuthorityPermissionConfig,msg=string}
// @Router /authorityPermission/preview [post]
func (a *AuthorityPermissionApi) Preview(c *gin.Context) {
	var req request.AuthorityPermissionSave
	if !bindPermissionAuthorityID(c, &req) {
		return
	}
	config, err := authorityPermissionService.Preview(c.Request.Context(), request.GetUserAuthorityId(c), req)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(config, "预览成功", c)
}

// Save
// @Tags AuthorityPermission
// @Summary 统一保存角色单独授权与权限组
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.AuthorityPermissionSave true "角色授权及版本"
// @Success 200 {object} common.Response{data=systemRes.AuthorityPermissionConfig,msg=string}
// @Router /authorityPermission/save [put]
func (a *AuthorityPermissionApi) Save(c *gin.Context) {
	var req request.AuthorityPermissionSave
	if !bindPermissionAuthorityID(c, &req) {
		return
	}
	config, err := authorityPermissionService.Save(c.Request.Context(), request.GetUserAuthorityId(c), req)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(config, "保存成功，权限已生效", c)
}

func bindPermissionAuthorityID(c *gin.Context, req *request.AuthorityPermissionSave) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		permissionAPIError(c, err)
		return false
	}
	if req.AuthorityId == 0 {
		common.FailWithMessage("角色ID不能为空", c)
		return false
	}
	return true
}
