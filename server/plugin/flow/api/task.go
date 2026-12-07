package api

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/flow/model"
)

type TaskApi struct{}

// GetMyTodoList
// @Tags FlowTask
// @Summary 获取我的待办
// @Security ApiKeyAuth
// @Param data query model.TaskSearch true "查询条件"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.TaskListItem},msg=string}
// @Router /flow/task/getMyTodoList [get]
func (a *TaskApi) GetMyTodoList(c *gin.Context) {
	a.taskPage(c, taskService.GetMyTodoList)
}

// GetMyDoneList
// @Tags FlowTask
// @Summary 获取我的已办
// @Security ApiKeyAuth
// @Param data query model.TaskSearch true "查询条件"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.TaskListItem},msg=string}
// @Router /flow/task/getMyDoneList [get]
func (a *TaskApi) GetMyDoneList(c *gin.Context) {
	a.taskPage(c, taskService.GetMyDoneList)
}

// GetMyCcList
// @Tags FlowTask
// @Summary 获取我的待阅
// @Security ApiKeyAuth
// @Param data query model.TaskSearch true "查询条件"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.TaskListItem},msg=string}
// @Router /flow/task/getMyCcList [get]
func (a *TaskApi) GetMyCcList(c *gin.Context) {
	a.taskPage(c, taskService.GetMyCCList)
}

func (a *TaskApi) taskPage(
	c *gin.Context,
	query func(context.Context, model.TaskSearch) ([]model.TaskListItem, int64, error),
) {
	var info model.TaskSearch
	if err := c.ShouldBindQuery(&info); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := query(c.Request.Context(), info)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithDetailed(common.PageResult{List: list, Total: total, Page: info.Page, PageSize: info.PageSize}, "获取成功", c)
}

// GetMyStartedList
// @Tags FlowTask
// @Summary 获取我发起的流程
// @Security ApiKeyAuth
// @Param data query model.TaskSearch true "查询条件"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.WorkListItem},msg=string}
// @Router /flow/task/getMyStartedList [get]
func (a *TaskApi) GetMyStartedList(c *gin.Context) {
	var info model.TaskSearch
	if err := c.ShouldBindQuery(&info); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := taskService.GetMyStartedList(c.Request.Context(), info)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithDetailed(common.PageResult{List: list, Total: total, Page: info.Page, PageSize: info.PageSize}, "获取成功", c)
}

// GetMyCount
// @Tags FlowTask
// @Summary 获取流程任务角标
// @Security ApiKeyAuth
// @Success 200 {object} common.Response{data=model.TaskCounts,msg=string}
// @Router /flow/task/getMyCount [get]
func (a *TaskApi) GetMyCount(c *gin.Context) {
	counts, err := taskService.GetMyCount(c.Request.Context())
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithData(counts, c)
}

// Claim
// @Tags FlowTask
// @Summary 抢占或签任务
// @Security ApiKeyAuth
// @Param data body model.ClaimTask true "抢占请求"
// @Success 200 {object} common.Response{data=model.FlowTask,msg=string}
// @Router /flow/task/claim [post]
func (a *TaskApi) Claim(c *gin.Context) {
	var req model.ClaimTask
	if !bindJSON(c, &req) {
		return
	}
	result, err := taskService.Claim(c.Request.Context(), req)
	respondResult(c, result, err, "抢占成功")
}

// Complete
// @Tags FlowTask
// @Summary 办理审批任务
// @Security ApiKeyAuth
// @Param data body model.CompleteTask true "办理请求"
// @Success 200 {object} common.Response{data=model.TaskCompleteResult,msg=string}
// @Router /flow/task/complete [post]
func (a *TaskApi) Complete(c *gin.Context) {
	var req model.CompleteTask
	if !bindJSON(c, &req) {
		return
	}
	result, err := taskService.Complete(c.Request.Context(), req)
	respondResult(c, result, err, "办理成功")
}

// Transfer
// @Tags FlowTask
// @Summary 转办任务
// @Security ApiKeyAuth
// @Param data body model.TransferTask true "转办请求"
// @Success 200 {object} common.Response{data=model.FlowTask,msg=string}
// @Router /flow/task/transfer [post]
func (a *TaskApi) Transfer(c *gin.Context) {
	var req model.TransferTask
	if !bindJSON(c, &req) {
		return
	}
	result, err := taskService.Transfer(c.Request.Context(), req)
	respondResult(c, result, err, "转办成功")
}

// AddSign
// @Tags FlowTask
// @Summary 前加签或后加签
// @Security ApiKeyAuth
// @Param data body model.AddSignTask true "加签请求"
// @Success 200 {object} common.Response{data=[]model.FlowTask,msg=string}
// @Router /flow/task/addSign [post]
func (a *TaskApi) AddSign(c *gin.Context) {
	var req model.AddSignTask
	if !bindJSON(c, &req) {
		return
	}
	result, err := taskService.AddSign(c.Request.Context(), req)
	respondResult(c, result, err, "加签成功")
}

// MarkRead
// @Tags FlowTask
// @Summary 标记抄送已阅
// @Security ApiKeyAuth
// @Param data body model.TaskID true "任务"
// @Success 200 {object} common.Response{data=model.FlowTask,msg=string}
// @Router /flow/task/markRead [post]
func (a *TaskApi) MarkRead(c *gin.Context) {
	var req model.TaskID
	if !bindJSON(c, &req) {
		return
	}
	result, err := taskService.MarkRead(c.Request.Context(), req)
	respondResult(c, result, err, "已标记")
}

// CommentCC
// @Tags FlowTask
// @Summary 抄送留言
// @Security ApiKeyAuth
// @Param data body model.CommentCC true "留言"
// @Success 200 {object} common.Response{data=model.FlowTask,msg=string}
// @Router /flow/task/commentCc [post]
func (a *TaskApi) CommentCC(c *gin.Context) {
	var req model.CommentCC
	if !bindJSON(c, &req) {
		return
	}
	result, err := taskService.CommentCC(c.Request.Context(), req)
	respondResult(c, result, err, "留言成功")
}
