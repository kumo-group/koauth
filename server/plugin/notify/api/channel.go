package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/notify/model"
)

type channelAPI struct{}

// Create 创建通道配置
// @Tags Notify
// @Summary 创建通知通道
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.ChannelInput true "通道配置"
// @Success 200 {object} common.Response{data=model.ChannelConfig,msg=string} "创建成功"
// @Router /notify/channel [post]
func (a *channelAPI) Create(c *gin.Context) {
	var input model.ChannelInput
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	record, err := serviceChannel.Create(c.Request.Context(), input)
	respond(c, record, "创建成功", err)
}

// Update 更新通道配置
// @Tags Notify
// @Summary 更新通知通道
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.ChannelInput true "通道配置"
// @Success 200 {object} common.Response{data=model.ChannelConfig,msg=string} "保存成功"
// @Router /notify/channel [put]
func (a *channelAPI) Update(c *gin.Context) {
	var input model.ChannelInput
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	record, err := serviceChannel.Update(c.Request.Context(), input)
	respond(c, record, "保存成功", err)
}

// Delete 删除通道配置
// @Tags Notify
// @Summary 删除通知通道
// @Security ApiKeyAuth
// @Produce application/json
// @Param ID query integer true "通道ID"
// @Success 200 {object} common.Response{msg=string} "删除成功"
// @Router /notify/channel [delete]
func (a *channelAPI) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("ID"), 10, 64)
	if err != nil {
		common.FailWithMessage("通道ID非法", c)
		return
	}
	respond(c, nil, "删除成功", serviceChannel.Delete(c.Request.Context(), uint(id)))
}

// List 通道列表
// @Tags Notify
// @Summary 分页获取通知通道列表
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query model.ChannelSearch true "通道查询条件"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.ChannelView},msg=string} "获取成功"
// @Router /notify/channels [get]
func (a *channelAPI) List(c *gin.Context) {
	var search model.ChannelSearch
	if err := c.ShouldBindQuery(&search); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceChannel.List(c.Request.Context(), search)
	if err != nil {
		fail(c, err)
		return
	}
	common.OkWithDetailed(common.PageResult{
		List: list, Total: total, Page: search.Page, PageSize: search.PageSize,
	}, "获取成功", c)
}

// Test 通道连通性测试
// @Tags Notify
// @Summary 测试通知通道连通性
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.ChannelTest true "测试请求"
// @Success 200 {object} common.Response{msg=string} "测试成功"
// @Router /notify/channel/test [post]
func (a *channelAPI) Test(c *gin.Context) {
	var input model.ChannelTest
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	respond(c, nil, "测试成功", serviceChannel.Test(c.Request.Context(), input))
}

type preferenceAPI struct{}

// GetMy 我的通知偏好
// @Tags Notify
// @Summary 获取我的通知偏好
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} common.Response{data=model.PreferenceView,msg=string} "获取成功"
// @Router /notify/preference/getMy [get]
func (a *preferenceAPI) GetMy(c *gin.Context) {
	view, err := servicePreference.GetMy(c.Request.Context(), request.GetUserID(c))
	respond(c, view, "获取成功", err)
}

// UpdateMy 保存我的通知偏好
// @Tags Notify
// @Summary 保存我的通知偏好
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.PreferenceUpdate true "偏好设置"
// @Success 200 {object} common.Response{msg=string} "保存成功"
// @Router /notify/preference/updateMy [put]
func (a *preferenceAPI) UpdateMy(c *gin.Context) {
	var input model.PreferenceUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	respond(c, nil, "保存成功", servicePreference.UpdateMy(c.Request.Context(), request.GetUserID(c), input))
}

var (
	_ model.ChannelConfig
	_ model.ChannelView
	_ model.PreferenceView
)
