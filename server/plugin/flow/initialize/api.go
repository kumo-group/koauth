package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	pluginUtils "github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	entities := apiEntities()
	if err := upsertFlowAPIs(ctx, entities); err != nil {
		return
	}
	pluginUtils.RegisterApis(entities...)
}

func apiEntities() []system.SysApi {
	return []system.SysApi{
		{Path: "/flow/createFlow", Description: "创建流程", ApiGroup: "流程中心", Method: "POST"},
		{Path: "/flow/deleteFlow", Description: "删除流程", ApiGroup: "流程中心", Method: "DELETE"},
		{Path: "/flow/deleteFlowByIds", Description: "批量删除流程", ApiGroup: "流程中心", Method: "DELETE"},
		{Path: "/flow/updateFlow", Description: "更新流程", ApiGroup: "流程中心", Method: "PUT"},
		{Path: "/flow/findFlow", Description: "查询流程", ApiGroup: "流程中心", Method: "GET"},
		{Path: "/flow/getFlowList", Description: "获取流程列表", ApiGroup: "流程中心", Method: "GET"},
		{Path: "/flow/findGraph", Description: "查询流程图", ApiGroup: "流程中心", Method: "GET"},
		{Path: "/flow/saveGraph", Description: "保存流程图", ApiGroup: "流程中心", Method: "POST"},

		{Path: "/flow/task/getMyTodoList", Description: "获取我的待办", ApiGroup: "流程任务", Method: "GET"},
		{Path: "/flow/task/getMyDoneList", Description: "获取我的已办", ApiGroup: "流程任务", Method: "GET"},
		{Path: "/flow/task/getMyCcList", Description: "获取我的待阅", ApiGroup: "流程任务", Method: "GET"},
		{Path: "/flow/task/getMyStartedList", Description: "获取我发起的流程", ApiGroup: "流程任务", Method: "GET"},
		{Path: "/flow/task/getMyCount", Description: "获取流程任务角标", ApiGroup: "流程任务", Method: "GET"},
		{Path: "/flow/task/claim", Description: "抢占或签任务", ApiGroup: "流程任务", Method: "POST"},
		{Path: "/flow/task/complete", Description: "办理流程任务", ApiGroup: "流程任务", Method: "POST"},
		{Path: "/flow/task/transfer", Description: "转办流程任务", ApiGroup: "流程任务", Method: "POST"},
		{Path: "/flow/task/addSign", Description: "加签流程任务", ApiGroup: "流程任务", Method: "POST"},
		{Path: "/flow/task/markRead", Description: "标记抄送已阅", ApiGroup: "流程任务", Method: "POST"},
		{Path: "/flow/task/commentCc", Description: "抄送留言", ApiGroup: "流程任务", Method: "POST"},

		{Path: "/flow/work/start", Description: "发起流程", ApiGroup: "流程实例", Method: "POST"},
		{Path: "/flow/work/getStartableList", Description: "获取可发起流程", ApiGroup: "流程实例", Method: "GET"},
		{Path: "/flow/work/getFlowOptions", Description: "获取实例筛选流程选项", ApiGroup: "流程实例", Method: "GET"},
		{Path: "/flow/work/getList", Description: "获取流程实例", ApiGroup: "流程实例", Method: "GET"},
		{Path: "/flow/work/getDetail", Description: "获取实例详情", ApiGroup: "流程实例", Method: "GET"},
		{Path: "/flow/work/getTimeline", Description: "获取实例时间轴", ApiGroup: "流程实例", Method: "GET"},
		{Path: "/flow/work/withdraw", Description: "撤回流程实例", ApiGroup: "流程实例", Method: "POST"},
		{Path: "/flow/work/cancel", Description: "终止流程实例", ApiGroup: "流程实例", Method: "POST"},
		{Path: "/flow/work/urge", Description: "催办流程实例", ApiGroup: "流程实例", Method: "POST"},

		{Path: "/flow/version/publish", Description: "发布流程版本", ApiGroup: "流程治理", Method: "POST"},
		{Path: "/flow/version/getList", Description: "获取版本列表", ApiGroup: "流程治理", Method: "GET"},
		{Path: "/flow/version/rollback", Description: "回滚流程版本", ApiGroup: "流程治理", Method: "POST"},
		{Path: "/flow/version/setStatus", Description: "启停流程版本", ApiGroup: "流程治理", Method: "PUT"},
		{Path: "/flow/grant/getGrants", Description: "获取流程授权", ApiGroup: "流程治理", Method: "GET"},
		{Path: "/flow/grant/setGrants", Description: "保存流程授权", ApiGroup: "流程治理", Method: "POST"},
		{Path: "/flow/config/getConfig", Description: "获取流程运行配置", ApiGroup: "流程治理", Method: "GET"},
		{Path: "/flow/config/updateConfig", Description: "更新流程运行配置", ApiGroup: "流程治理", Method: "PUT"},
		{Path: "/flow/delegation/getList", Description: "获取我的委托规则", ApiGroup: "流程委托", Method: "GET"},
		{Path: "/flow/delegation/getFlowOptions", Description: "获取委托范围流程选项", ApiGroup: "流程委托", Method: "GET"},
		{Path: "/flow/delegation/create", Description: "创建委托规则", ApiGroup: "流程委托", Method: "POST"},
		{Path: "/flow/delegation/update", Description: "更新委托规则", ApiGroup: "流程委托", Method: "PUT"},
		{Path: "/flow/delegation/delete", Description: "删除委托规则", ApiGroup: "流程委托", Method: "DELETE"},
		{Path: "/flow/checkup/getGraphIssues", Description: "获取流程定义体检问题", ApiGroup: "流程体检", Method: "GET"},
		{Path: "/flow/checkup/getRuntimeIssues", Description: "获取流程运行问题", ApiGroup: "流程体检", Method: "GET"},
		{Path: "/flow/checkup/retryNotification", Description: "重新补偿流程通知", ApiGroup: "流程体检", Method: "POST"},
	}
}
