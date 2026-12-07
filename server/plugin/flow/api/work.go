package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/flow/model"
)

type WorkApi struct{}

// Start
// @Tags FlowWork
// @Summary 发起流程实例
// @Security ApiKeyAuth
// @Param data body model.StartWork true "发起请求"
// @Success 200 {object} common.Response{data=model.TransitionExample,msg=string}
// @Router /flow/work/start [post]
func (a *WorkApi) Start(c *gin.Context) {
	var req model.StartWork
	if !bindJSON(c, &req) {
		return
	}
	var result model.TransitionExample
	result, err := workService.Start(c.Request.Context(), req)
	respondResult(c, result, err, "发起成功")
}

// GetStartableList
// @Tags FlowWork
// @Summary 获取可发起流程目录
// @Security ApiKeyAuth
// @Success 200 {object} common.Response{data=[]model.StartableFlow,msg=string}
// @Router /flow/work/getStartableList [get]
func (a *WorkApi) GetStartableList(c *gin.Context) {
	var result []model.StartableFlow
	result, err := workService.GetStartableList(c.Request.Context())
	respondResult(c, result, err, "获取成功")
}

// GetFlowOptions
// @Tags FlowWork
// @Summary 获取实例筛选流程选项
// @Security ApiKeyAuth
// @Param view query string true "related 或 management"
// @Success 200 {object} common.Response{data=[]model.FlowOption,msg=string}
// @Router /flow/work/getFlowOptions [get]
func (a *WorkApi) GetFlowOptions(c *gin.Context) {
	var result []model.FlowOption
	result, err := workService.GetFlowOptions(c.Request.Context(), c.Query("view"))
	respondResult(c, result, err, "获取成功")
}

// GetList
// @Tags FlowWork
// @Summary 获取流程实例列表
// @Security ApiKeyAuth
// @Param data query model.WorkSearch true "查询条件"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.WorkListItem},msg=string}
// @Router /flow/work/getList [get]
func (a *WorkApi) GetList(c *gin.Context) {
	var info model.WorkSearch
	if err := c.ShouldBindQuery(&info); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	flowUUID, ok := bindOptionalQueryUUID(c, "flowUUID")
	if !ok {
		return
	}
	info.FlowUUID = flowUUID
	list, total, err := workService.GetList(c.Request.Context(), info)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithDetailed(common.PageResult{List: list, Total: total, Page: info.Page, PageSize: info.PageSize}, "获取成功", c)
}

// GetDetail
// @Tags FlowWork
// @Summary 获取流程实例详情
// @Security ApiKeyAuth
// @Param data query model.WorkUUID true "实例UUID"
// @Success 200 {object} common.Response{data=model.WorkDetail,msg=string}
// @Router /flow/work/getDetail [get]
func (a *WorkApi) GetDetail(c *gin.Context) {
	workUUID, ok := bindRequiredQueryUUID(c, "workUUID")
	if !ok {
		return
	}
	result, err := workService.GetDetail(c.Request.Context(), workUUID)
	respondResult(c, result, err, "获取成功")
}

// GetTimeline
// @Tags FlowWork
// @Summary 获取流程实例时间轴
// @Security ApiKeyAuth
// @Param data query model.WorkUUID true "实例UUID"
// @Success 200 {object} common.Response{data=[]model.TimelineItem,msg=string}
// @Router /flow/work/getTimeline [get]
func (a *WorkApi) GetTimeline(c *gin.Context) {
	workUUID, ok := bindRequiredQueryUUID(c, "workUUID")
	if !ok {
		return
	}
	result, err := workService.GetTimeline(c.Request.Context(), workUUID)
	respondResult(c, result, err, "获取成功")
}

// Withdraw
// @Tags FlowWork
// @Summary 发起人撤回实例
// @Security ApiKeyAuth
// @Param data body model.WorkAction true "撤回请求"
// @Success 200 {object} common.Response{data=model.TransitionExample,msg=string}
// @Router /flow/work/withdraw [post]
func (a *WorkApi) Withdraw(c *gin.Context) {
	var req model.WorkAction
	if !bindJSON(c, &req) {
		return
	}
	result, err := workService.Withdraw(c.Request.Context(), req)
	respondResult(c, result, err, "撤回成功")
}

// Cancel
// @Tags FlowWork
// @Summary 管理员终止实例
// @Security ApiKeyAuth
// @Param data body model.WorkAction true "终止请求"
// @Success 200 {object} common.Response{data=model.TransitionExample,msg=string}
// @Router /flow/work/cancel [post]
func (a *WorkApi) Cancel(c *gin.Context) {
	var req model.WorkAction
	if !bindJSON(c, &req) {
		return
	}
	result, err := workService.Cancel(c.Request.Context(), req)
	respondResult(c, result, err, "终止成功")
}

// Urge
// @Tags FlowWork
// @Summary 催办实例
// @Security ApiKeyAuth
// @Param data body model.WorkAction true "催办请求"
// @Success 200 {object} common.Response{data=model.UrgeResult,msg=string}
// @Router /flow/work/urge [post]
func (a *WorkApi) Urge(c *gin.Context) {
	var req model.WorkAction
	if !bindJSON(c, &req) {
		return
	}
	result, err := workService.Urge(c.Request.Context(), req)
	respondResult(c, result, err, "催办成功")
}
