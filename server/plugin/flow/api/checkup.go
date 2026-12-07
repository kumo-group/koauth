package api

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/flow/model"
)

type CheckupApi struct{}

// GetGraphIssues
// @Tags FlowCheckup
// @Summary 获取流程定义体检问题
// @Security ApiKeyAuth
// @Param data query model.CheckupSearch true "体检筛选"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.CheckupIssue},msg=string}
// @Router /flow/checkup/getGraphIssues [get]
func (a *CheckupApi) GetGraphIssues(c *gin.Context) {
	var info model.CheckupSearch
	if err := c.ShouldBindQuery(&info); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	flowUUID, ok := bindOptionalQueryUUID(c, "flowUUID")
	if !ok {
		return
	}
	info.FlowUUID = flowUUID
	list, total, err := checkupService.GetGraphIssues(c.Request.Context(), info)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithDetailed(common.PageResult{
		List: list, Total: total, Page: info.Page, PageSize: info.PageSize,
	}, "获取成功", c)
}

// GetRuntimeIssues
// @Tags FlowCheckup
// @Summary 获取流程运行体检问题
// @Security ApiKeyAuth
// @Param data query model.CheckupSearch true "体检筛选"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.CheckupIssue},msg=string}
// @Router /flow/checkup/getRuntimeIssues [get]
func (a *CheckupApi) GetRuntimeIssues(c *gin.Context) {
	var info model.CheckupSearch
	if err := c.ShouldBindQuery(&info); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	flowUUID, ok := bindOptionalQueryUUID(c, "flowUUID")
	if !ok {
		return
	}
	info.FlowUUID = flowUUID
	list, total, err := checkupService.GetRuntimeIssues(c.Request.Context(), info, time.Now().UTC())
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithDetailed(common.PageResult{
		List: list, Total: total, Page: info.Page, PageSize: info.PageSize,
	}, "获取成功", c)
}

// RetryNotification
// @Tags FlowCheckup
// @Summary 重新补偿最终失败的流程通知
// @Security ApiKeyAuth
// @Param data body model.RetryNotification true "重试请求"
// @Success 200 {object} common.Response{data=model.NotificationRetryResult,msg=string}
// @Router /flow/checkup/retryNotification [post]
func (a *CheckupApi) RetryNotification(c *gin.Context) {
	var req model.RetryNotification
	if !bindJSON(c, &req) {
		return
	}
	result, err := checkupService.RetryNotification(c.Request.Context(), req)
	respondResult(c, result, err, "已重置为待补偿")
}

var (
	_ = model.FlowTask{}
	_ = model.CheckupIssue{}
	_ = model.NotificationRetryResult{}
)
