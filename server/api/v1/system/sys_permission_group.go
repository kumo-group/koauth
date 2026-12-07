package system

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/request"
	systemRes "github.com/kumo-group/koauth/model/response"
)

type PermissionGroupApi struct{}

// List
// @Tags PermissionGroup
// @Summary 分页查询权限组
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.PermissionGroupSearch true "分页与筛选"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]systemRes.PermissionGroupDetail},msg=string}
// @Router /permissionGroup/list [post]
func (a *PermissionGroupApi) List(c *gin.Context) {
	var req request.PermissionGroupSearch
	if err := c.ShouldBindJSON(&req); err != nil {
		permissionAPIError(c, err)
		return
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	limit, _ := req.LimitOffset()
	if req.Page < 1 {
		req.Page = 1
	}
	req.PageSize = limit
	var list []systemRes.PermissionGroupDetail
	list, total, err := permissionGroupService.List(c.Request.Context(), request.GetUserAuthorityId(c), req)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(common.PageResult{List: list, Total: total, Page: req.Page, PageSize: req.PageSize}, "获取成功", c)
}

// Get
// @Tags PermissionGroup
// @Summary 获取权限组详情
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.PermissionGroupVersion true "权限组ID"
// @Success 200 {object} common.Response{data=systemRes.PermissionGroupDetail,msg=string}
// @Router /permissionGroup/get [post]
func (a *PermissionGroupApi) Get(c *gin.Context) {
	var req request.PermissionGroupVersion
	if !bindPermissionGroupID(c, &req) {
		return
	}
	detail, err := permissionGroupService.Get(c.Request.Context(), request.GetUserAuthorityId(c), req.ID)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(detail, "获取成功", c)
}

// Create
// @Tags PermissionGroup
// @Summary 创建权限组
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.PermissionGroupSave true "组定义及成员"
// @Success 200 {object} common.Response{data=systemRes.PermissionGroupDetail,msg=string}
// @Router /permissionGroup/create [post]
func (a *PermissionGroupApi) Create(c *gin.Context) {
	var req request.PermissionGroupSave
	if err := c.ShouldBindJSON(&req); err != nil {
		permissionAPIError(c, err)
		return
	}
	detail, err := permissionGroupService.Create(c.Request.Context(), request.GetUserAuthorityId(c), req)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(detail, "创建成功", c)
}

// Update
// @Tags PermissionGroup
// @Summary 更新权限组及所有引用角色
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.PermissionGroupSave true "组定义及预览版本"
// @Success 200 {object} common.Response{data=systemRes.PermissionGroupDetail,msg=string}
// @Router /permissionGroup/update [put]
func (a *PermissionGroupApi) Update(c *gin.Context) {
	var req request.PermissionGroupSave
	if err := c.ShouldBindJSON(&req); err != nil {
		permissionAPIError(c, err)
		return
	}
	detail, err := permissionGroupService.Update(c.Request.Context(), request.GetUserAuthorityId(c), req)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(detail, "更新成功，引用角色权限已生效", c)
}

// Preview
// @Tags PermissionGroup
// @Summary 预览权限组变更对角色的影响
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.PermissionGroupSave true "组草稿"
// @Success 200 {object} common.Response{data=systemRes.PermissionGroupPreview,msg=string}
// @Router /permissionGroup/preview [post]
func (a *PermissionGroupApi) Preview(c *gin.Context) {
	var req request.PermissionGroupSave
	if err := c.ShouldBindJSON(&req); err != nil {
		permissionAPIError(c, err)
		return
	}
	preview, err := permissionGroupService.Preview(c.Request.Context(), request.GetUserAuthorityId(c), req)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(preview, "预览成功", c)
}

// Copy
// @Tags PermissionGroup
// @Summary 复制权限组定义及成员
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.PermissionGroupCopy true "来源组及新名称编码"
// @Success 200 {object} common.Response{data=systemRes.PermissionGroupDetail,msg=string}
// @Router /permissionGroup/copy [post]
func (a *PermissionGroupApi) Copy(c *gin.Context) {
	var req request.PermissionGroupCopy
	if err := c.ShouldBindJSON(&req); err != nil {
		permissionAPIError(c, err)
		return
	}
	detail, err := permissionGroupService.Copy(c.Request.Context(), request.GetUserAuthorityId(c), req)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(detail, "复制成功", c)
}

// Delete
// @Tags PermissionGroup
// @Summary 删除未被引用的权限组
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.PermissionGroupVersion true "组ID及版本"
// @Success 200 {object} common.Response{msg=string}
// @Router /permissionGroup/delete [delete]
func (a *PermissionGroupApi) Delete(c *gin.Context) {
	var req request.PermissionGroupVersion
	if !bindPermissionGroupID(c, &req) {
		return
	}
	if err := permissionGroupService.Delete(c.Request.Context(), request.GetUserAuthorityId(c), req); err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithMessage("删除成功", c)
}

// References
// @Tags PermissionGroup
// @Summary 获取权限组引用角色
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param data body request.PermissionGroupVersion true "权限组ID"
// @Success 200 {object} common.Response{data=[]systemRes.PermissionRoleReference,msg=string}
// @Router /permissionGroup/references [post]
func (a *PermissionGroupApi) References(c *gin.Context) {
	var req request.PermissionGroupVersion
	if !bindPermissionGroupID(c, &req) {
		return
	}
	roles, err := permissionGroupService.References(c.Request.Context(), request.GetUserAuthorityId(c), req.ID)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithDetailed(roles, "获取成功", c)
}

func bindPermissionGroupID(c *gin.Context, req *request.PermissionGroupVersion) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		permissionAPIError(c, err)
		return false
	}
	if req.ID == 0 {
		common.FailWithMessage("权限组ID不能为空", c)
		return false
	}
	return true
}

func permissionAPIError(c *gin.Context, err error) {
	logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("权限配置操作失败")
	common.FailWithMessage(err.Error(), c)
}
