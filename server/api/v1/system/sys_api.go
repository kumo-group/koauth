package system

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	systemReq "github.com/kumo-group/koauth/model/request"
	systemRes "github.com/kumo-group/koauth/model/response"
	"github.com/kumo-group/koauth/model/system"
)

type SystemApiApi struct{}

// CreateApi
// @Tags      SysApi
// @Summary   创建基础api
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      system.SysApi                  true  "api路径, api中文描述, api组, 方法"
// @Success   200   {object}  common.Response{msg=string}  "创建基础api"
// @Router    /api/createApi [post]
func (s *SystemApiApi) CreateApi(c *gin.Context) {
	var api system.SysApi
	err := c.ShouldBindJSON(&api)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(api, common.ApiVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	created, err := apiService.CreateApi(c.Request.Context(), api)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("创建失败!")
		common.FailWithMessage("创建失败", c)
		return
	}
	common.OkWithDetailed(created, "创建成功", c)
}

// SyncApi
// @Tags      SysApi
// @Summary   同步API
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Success   200   {object}  common.Response{msg=string}  "同步API"
// @Router    /api/syncApi [get]
func (s *SystemApiApi) SyncApi(c *gin.Context) {
	newApis, deleteApis, ignoreApis, err := apiService.SyncApi(c.Request.Context())
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("同步失败!")
		common.FailWithMessage("同步失败", c)
		return
	}
	common.OkWithData(gin.H{
		"newApis":    newApis,
		"deleteApis": deleteApis,
		"ignoreApis": ignoreApis,
	}, c)
}

// GetApiGroups
// @Tags      SysApi
// @Summary   获取API分组
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Success   200   {object}  common.Response{msg=string}  "获取API分组"
// @Router    /api/getApiGroups [get]
func (s *SystemApiApi) GetApiGroups(c *gin.Context) {
	groups, apiGroupMap, err := apiService.GetApiGroups(c.Request.Context())
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	common.OkWithData(gin.H{
		"groups":      groups,
		"apiGroupMap": apiGroupMap,
	}, c)
}

// IgnoreApi
// @Tags      IgnoreApi
// @Summary   忽略API
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Success   200   {object}  common.Response{msg=string}  "同步API"
// @Router    /api/ignoreApi [post]
func (s *SystemApiApi) IgnoreApi(c *gin.Context) {
	var ignoreApi system.SysIgnoreApi
	err := c.ShouldBindJSON(&ignoreApi)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = apiService.IgnoreApi(c.Request.Context(), ignoreApi)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("忽略失败!")
		common.FailWithMessage("忽略失败", c)
		return
	}
	common.Ok(c)
}

// EnterSyncApi
// @Tags      SysApi
// @Summary   确认同步API
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Success   200   {object}  common.Response{msg=string}  "确认同步API"
// @Router    /api/enterSyncApi [post]
func (s *SystemApiApi) EnterSyncApi(c *gin.Context) {
	var syncApi systemRes.SysSyncApis
	err := c.ShouldBindJSON(&syncApi)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = apiService.EnterSyncApi(c.Request.Context(), syncApi)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("忽略失败!")
		common.FailWithMessage("忽略失败", c)
		return
	}
	common.Ok(c)
}

// DeleteApi
// @Tags      SysApi
// @Summary   删除api
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      system.SysApi                  true  "ID"
// @Success   200   {object}  common.Response{msg=string}  "删除api"
// @Router    /api/deleteApi [post]
func (s *SystemApiApi) DeleteApi(c *gin.Context) {
	var api system.SysApi
	err := c.ShouldBindJSON(&api)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(api.KMA_MODEL, common.IdVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = apiService.DeleteApi(c.Request.Context(), api)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("删除失败!")
		common.FailWithMessage("删除失败", c)
		return
	}
	common.OkWithMessage("删除成功", c)
}

// GetApiList
// @Tags      SysApi
// @Summary   分页获取API列表
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.SearchApiParams                               true  "分页获取API列表"
// @Success   200   {object}  common.Response{data=common.PageResult,msg=string}  "分页获取API列表,返回包括列表,总数,页码,每页数量"
// @Router    /api/getApiList [post]
func (s *SystemApiApi) GetApiList(c *gin.Context) {
	var pageInfo systemReq.SearchApiParams
	err := c.ShouldBindJSON(&pageInfo)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(pageInfo.PageInfo, common.PageInfoVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := apiService.GetAPIInfoList(c.Request.Context(), pageInfo.SysApi, pageInfo.PageInfo, pageInfo.OrderKey, pageInfo.Desc)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	common.OkWithDetailed(common.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

// GetApiById
// @Tags      SysApi
// @Summary   根据id获取api
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      common.GetById                                   true  "根据id获取api"
// @Success   200   {object}  common.Response{data=systemRes.SysAPIResponse}  "根据id获取api,返回包括api详情"
// @Router    /api/getApiById [post]
func (s *SystemApiApi) GetApiById(c *gin.Context) {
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
	api, err := apiService.GetApiById(c.Request.Context(), idInfo.ID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	common.OkWithDetailed(systemRes.SysAPIResponse{Api: api}, "获取成功", c)
}

// UpdateApi
// @Tags      SysApi
// @Summary   修改基础api
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      system.SysApi                  true  "api路径, api中文描述, api组, 方法"
// @Success   200   {object}  common.Response{msg=string}  "修改基础api"
// @Router    /api/updateApi [post]
func (s *SystemApiApi) UpdateApi(c *gin.Context) {
	var api system.SysApi
	err := c.ShouldBindJSON(&api)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(api, common.ApiVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = apiService.UpdateApi(c.Request.Context(), api)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("修改失败!")
		common.FailWithMessage("修改失败", c)
		return
	}
	common.OkWithMessage("修改成功", c)
}

// GetAllApis
// @Tags      SysApi
// @Summary   获取所有的Api 不分页
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Success   200  {object}  common.Response{data=systemRes.SysAPIListResponse,msg=string}  "获取所有的Api 不分页,返回包括api列表"
// @Router    /api/getAllApis [post]
func (s *SystemApiApi) GetAllApis(c *gin.Context) {
	authorityID := systemReq.GetUserAuthorityId(c)
	apis, err := apiService.GetAllApis(c.Request.Context(), authorityID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	common.OkWithDetailed(systemRes.SysAPIListResponse{Apis: apis}, "获取成功", c)
}

// DeleteApisByIds
// @Tags      SysApi
// @Summary   删除选中Api
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      common.IdsReq                 true  "ID"
// @Success   200   {object}  common.Response{msg=string}  "删除选中Api"
// @Router    /api/deleteApisByIds [delete]
func (s *SystemApiApi) DeleteApisByIds(c *gin.Context) {
	var ids common.IdsReq
	err := c.ShouldBindJSON(&ids)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = apiService.DeleteApisByIds(c.Request.Context(), ids)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("删除失败!")
		common.FailWithMessage("删除失败", c)
		return
	}
	common.OkWithMessage("删除成功", c)
}

// FreshCasbin
// @Tags      SysApi
// @Summary   刷新casbin缓存
// @accept    application/json
// @Produce   application/json
// @Success   200   {object}  common.Response{msg=string}  "刷新成功"
// @Router    /api/freshCasbin [get]
func (s *SystemApiApi) FreshCasbin(c *gin.Context) {
	err := casbinService.FreshCasbin()
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("刷新失败!")
		common.FailWithMessage("刷新失败", c)
		return
	}
	common.OkWithMessage("刷新成功", c)
}

// GetApiRoles
// @Tags      SysApi
// @Summary   获取指定API的直接授权、有效角色及来源
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     path    query     string                                                    true  "API路径"
// @Param     method  query     string                                                    true  "请求方法"
// @Success   200     {object}  common.Response{data=systemRes.PermissionResourceRoles,msg=string}  "获取成功"
// @Router    /api/getApiRoles [get]
func (s *SystemApiApi) GetApiRoles(c *gin.Context) {
	path := c.Query("path")
	method := c.Query("method")
	if path == "" || method == "" {
		common.FailWithMessage("API路径和请求方法不能为空", c)
		return
	}
	roles, err := authorityPermissionService.GetDirectApiRoles(c.Request.Context(), systemReq.GetUserAuthorityId(c), path, method)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败"+err.Error(), c)
		return
	}
	common.OkWithDetailed(roles, "获取成功", c)
}

// SetApiRoles
// @Tags      SysApi
// @Summary   更新某API的直接授权角色，保留权限组来源
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.SetApiAuthorities    true  "API路径、请求方法和角色ID列表"
// @Success   200   {object}  common.Response{msg=string}  "设置成功"
// @Router    /api/setApiRoles [post]
func (s *SystemApiApi) SetApiRoles(c *gin.Context) {
	var req systemReq.SetApiAuthorities
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if req.Path == "" || req.Method == "" {
		common.FailWithMessage("API路径和请求方法不能为空", c)
		return
	}
	if req.ResourceRevision == "" {
		common.FailWithMessage("资源目录版本不能为空，请重新读取后保存", c)
		return
	}
	if err := casbinService.SetApiAuthorities(c.Request.Context(), systemReq.GetUserAuthorityId(c), req.Path, req.Method, req.AuthorityIds, req.Revisions, req.ResourceRevision); err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithMessage("设置成功", c)
}
