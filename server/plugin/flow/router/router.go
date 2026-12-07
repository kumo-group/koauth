package router

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/middleware"
)

var Flow = new(flow)

type flow struct{}

// Init initializes flow routes.
func (r *flow) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	_ = public

	{
		group := private.Group("flow").Use(middleware.OperationRecord())
		group.POST("createFlow", apiFlow.CreateFlow)
		group.DELETE("deleteFlow", apiFlow.DeleteFlow)
		group.DELETE("deleteFlowByIds", apiFlow.DeleteFlowByIds)
		group.PUT("updateFlow", apiFlow.UpdateFlow)
		group.POST("saveGraph", apiFlow.SaveGraph)
	}
	{
		group := private.Group("flow")
		group.GET("findFlow", apiFlow.FindFlow)
		group.GET("getFlowList", apiFlow.GetFlowList)
		group.GET("findGraph", apiFlow.FindGraph)
	}
	{
		group := private.Group("flow/task").Use(middleware.OperationRecord())
		group.POST("claim", apiTask.Claim)
		group.POST("complete", apiTask.Complete)
		group.POST("transfer", apiTask.Transfer)
		group.POST("addSign", apiTask.AddSign)
		group.POST("markRead", apiTask.MarkRead)
		group.POST("commentCc", apiTask.CommentCC)
	}
	{
		group := private.Group("flow/task")
		group.GET("getMyTodoList", apiTask.GetMyTodoList)
		group.GET("getMyDoneList", apiTask.GetMyDoneList)
		group.GET("getMyCcList", apiTask.GetMyCcList)
		group.GET("getMyStartedList", apiTask.GetMyStartedList)
		group.GET("getMyCount", apiTask.GetMyCount)
	}
	{
		group := private.Group("flow/work").Use(middleware.OperationRecord())
		group.POST("start", apiWork.Start)
		group.POST("withdraw", apiWork.Withdraw)
		group.POST("cancel", apiWork.Cancel)
		group.POST("urge", apiWork.Urge)
	}
	{
		group := private.Group("flow/work")
		group.GET("getStartableList", apiWork.GetStartableList)
		group.GET("getFlowOptions", apiWork.GetFlowOptions)
		group.GET("getList", apiWork.GetList)
		group.GET("getDetail", apiWork.GetDetail)
		group.GET("getTimeline", apiWork.GetTimeline)
	}
	{
		group := private.Group("flow/version").Use(middleware.OperationRecord())
		group.POST("publish", apiAdmin.PublishVersion)
		group.POST("rollback", apiAdmin.RollbackVersion)
		group.PUT("setStatus", apiAdmin.SetVersionStatus)
	}
	{
		group := private.Group("flow/version")
		group.GET("getList", apiAdmin.GetVersionList)
	}
	{
		group := private.Group("flow/grant").Use(middleware.OperationRecord())
		group.POST("setGrants", apiAdmin.SetGrants)
	}
	{
		group := private.Group("flow/grant")
		group.GET("getGrants", apiAdmin.GetGrants)
	}
	{
		group := private.Group("flow/config").Use(middleware.OperationRecord())
		group.PUT("updateConfig", apiAdmin.UpdateConfig)
	}
	{
		group := private.Group("flow/config")
		group.GET("getConfig", apiAdmin.GetConfig)
	}
	{
		group := private.Group("flow/delegation").Use(middleware.OperationRecord())
		group.POST("create", apiDelegation.Create)
		group.PUT("update", apiDelegation.Update)
		group.DELETE("delete", apiDelegation.Delete)
	}
	{
		group := private.Group("flow/delegation")
		group.GET("getList", apiDelegation.GetList)
		group.GET("getFlowOptions", apiDelegation.GetFlowOptions)
	}
	{
		group := private.Group("flow/checkup").Use(middleware.OperationRecord())
		group.POST("retryNotification", apiCheckup.RetryNotification)
	}
	{
		group := private.Group("flow/checkup")
		group.GET("getGraphIssues", apiCheckup.GetGraphIssues)
		group.GET("getRuntimeIssues", apiCheckup.GetRuntimeIssues)
	}
}
