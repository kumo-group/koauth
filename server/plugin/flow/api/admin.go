package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/flow/model"
)

var _ = common.Response{}

type AdminApi struct{}

// PublishVersion
// @Tags FlowVersion
// @Summary 发布流程草稿版本
// @Security ApiKeyAuth
// @Param data body model.PublishVersion true "发布请求"
// @Success 200 {object} common.Response{data=model.FlowVersion,msg=string}
// @Router /flow/version/publish [post]
func (a *AdminApi) PublishVersion(c *gin.Context) {
	var req model.PublishVersion
	if !bindJSON(c, &req) {
		return
	}
	result, err := versionService.Publish(c.Request.Context(), req.FlowUUID, request.GetUserID(c))
	respondResult(c, result, err, "发布成功")
}

// GetVersionList
// @Tags FlowVersion
// @Summary 获取流程版本列表
// @Security ApiKeyAuth
// @Param data query model.FlowUUID true "流程 UUID"
// @Success 200 {object} common.Response{data=[]model.VersionListItem,msg=string}
// @Router /flow/version/getList [get]
func (a *AdminApi) GetVersionList(c *gin.Context) {
	flowUUID, ok := bindRequiredQueryUUID(c, "flowUUID")
	if !ok {
		return
	}
	var result []model.VersionListItem
	result, err := versionService.GetList(c.Request.Context(), flowUUID)
	respondResult(c, result, err, "获取成功")
}

// RollbackVersion
// @Tags FlowVersion
// @Summary 将历史版本回滚为新草稿
// @Security ApiKeyAuth
// @Param data body model.VersionAction true "回滚请求"
// @Success 200 {object} common.Response{data=model.FlowVersion,msg=string}
// @Router /flow/version/rollback [post]
func (a *AdminApi) RollbackVersion(c *gin.Context) {
	var req model.VersionAction
	if !bindJSON(c, &req) {
		return
	}
	result, err := versionService.Rollback(c.Request.Context(), req.FlowUUID, req.VersionID)
	respondResult(c, result, err, "回滚成功")
}

// SetVersionStatus
// @Tags FlowVersion
// @Summary 启用或停用当前发布版本
// @Security ApiKeyAuth
// @Param data body model.VersionStatus true "状态请求"
// @Success 200 {object} common.Response{data=model.FlowVersion,msg=string}
// @Router /flow/version/setStatus [put]
func (a *AdminApi) SetVersionStatus(c *gin.Context) {
	var req model.VersionStatus
	if !bindJSON(c, &req) {
		return
	}
	result, err := versionService.SetStatus(c.Request.Context(), req.FlowUUID, req.VersionID, req.Enabled)
	respondResult(c, result, err, "更新成功")
}

// GetGrants
// @Tags FlowGrant
// @Summary 获取流程对象授权
// @Security ApiKeyAuth
// @Param data query model.FlowUUID true "流程 UUID"
// @Success 200 {object} common.Response{data=[]model.FlowGrant,msg=string}
// @Router /flow/grant/getGrants [get]
func (a *AdminApi) GetGrants(c *gin.Context) {
	flowUUID, ok := bindRequiredQueryUUID(c, "flowUUID")
	if !ok {
		return
	}
	result, err := grantService.GetGrants(c.Request.Context(), flowUUID)
	respondResult(c, result, err, "获取成功")
}

// SetGrants
// @Tags FlowGrant
// @Summary 保存流程对象授权
// @Security ApiKeyAuth
// @Param data body model.GrantUpdate true "授权请求"
// @Success 200 {object} common.Response{data=[]model.FlowGrant,msg=string}
// @Router /flow/grant/setGrants [post]
func (a *AdminApi) SetGrants(c *gin.Context) {
	var req model.GrantUpdate
	if !bindJSON(c, &req) {
		return
	}
	result, err := grantService.SetGrants(c.Request.Context(), req.FlowUUID, req.Grants)
	respondResult(c, result, err, "保存成功")
}

// GetConfig
// @Tags FlowConfig
// @Summary 获取流程运行配置
// @Security ApiKeyAuth
// @Success 200 {object} common.Response{data=model.FlowConfig,msg=string}
// @Router /flow/config/getConfig [get]
func (a *AdminApi) GetConfig(c *gin.Context) {
	var result model.FlowConfig
	result, err := configService.Get(c.Request.Context())
	respondResult(c, result, err, "获取成功")
}

// UpdateConfig
// @Tags FlowConfig
// @Summary 更新流程运行配置
// @Security ApiKeyAuth
// @Param data body model.FlowConfig true "运行配置"
// @Success 200 {object} common.Response{data=model.FlowConfig,msg=string}
// @Router /flow/config/updateConfig [put]
func (a *AdminApi) UpdateConfig(c *gin.Context) {
	var req model.FlowConfig
	if !bindJSON(c, &req) {
		return
	}
	result, err := configService.Update(c.Request.Context(), req)
	respondResult(c, result, err, "更新成功")
}
