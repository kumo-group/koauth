package system

import (
	adapter "github.com/casbin/gorm-adapter/v3"
	sysModel "github.com/kumo-group/koauth/model/system"
)

func licenseAPIEntities() []sysModel.SysApi {
	return []sysModel.SysApi{
		// 通知中心
		{Path: "/notify/inbox/getMyList", Description: "获取我的站内信", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/inbox/getMyUnreadCount", Description: "获取我的未读数（建议选择）", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/inbox/markRead", Description: "标记站内信已读", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notify/inbox/markAllRead", Description: "全部标记已读", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notify/inbox/remove", Description: "移除站内信", ApiGroup: "通知中心", Method: "DELETE"},
		{Path: "/notify/message/recall", Description: "撤回消息", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notify/stream", Description: "订阅站内信实时推送（建议选择）", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/meta", Description: "获取通知枚举元数据", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/template", Description: "创建消息模板", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notify/template", Description: "更新消息模板", ApiGroup: "通知中心", Method: "PUT"},
		{Path: "/notify/template", Description: "删除消息模板", ApiGroup: "通知中心", Method: "DELETE"},
		{Path: "/notify/template", Description: "获取消息模板详情", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/templates", Description: "获取消息模板列表", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/template/preview", Description: "预览消息模板", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notify/template/test-form", Description: "获取消息模板测试表单", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/template/test", Description: "发送消息模板测试消息", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notify/channel", Description: "创建通知通道", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notify/channel", Description: "更新通知通道", ApiGroup: "通知中心", Method: "PUT"},
		{Path: "/notify/channel", Description: "删除通知通道", ApiGroup: "通知中心", Method: "DELETE"},
		{Path: "/notify/channels", Description: "获取通知通道列表", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/channel/test", Description: "测试通道连通性", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notify/preference/getMy", Description: "获取我的通知偏好", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/preference/updateMy", Description: "保存我的通知偏好", ApiGroup: "通知中心", Method: "PUT"},
		{Path: "/notify/deliveries", Description: "获取投递记录", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/delivery/resend", Description: "重发投递记录", ApiGroup: "通知中心", Method: "POST"},
		{Path: "/notify/config", Description: "获取通知运行配置", ApiGroup: "通知中心", Method: "GET"},
		{Path: "/notify/config", Description: "更新通知运行配置", ApiGroup: "通知中心", Method: "PUT"},

		// 流程接口由 flow 插件在启动时登记（ApiGroup 为“流程中心”），
		// 这里不再重复播种，避免同一 path+method 出现两条权限记录。

		// 数据集
		{Path: "/dataset/createDataset", Description: "创建数据集草稿", ApiGroup: "数据集", Method: "POST"},
		{Path: "/dataset/updateDataset", Description: "更新数据集草稿", ApiGroup: "数据集", Method: "PUT"},
		{Path: "/dataset/deleteDataset", Description: "删除数据集", ApiGroup: "数据集", Method: "DELETE"},
		{Path: "/dataset/getDatasetList", Description: "获取数据集列表", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/findDataset", Description: "获取数据集详情", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/publishDataset", Description: "发布数据集", ApiGroup: "数据集", Method: "POST"},
		{Path: "/dataset/testDataset", Description: "测试数据集草稿", ApiGroup: "数据集", Method: "POST"},
		{Path: "/dataset/describeDataset", Description: "查看数据集契约", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/executeDataset", Description: "执行数据集", ApiGroup: "数据集", Method: "POST"},
		{Path: "/dataset/getTables", Description: "获取数据表", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/getColumns", Description: "获取数据表字段", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/getConnections", Description: "获取数据库连接别名", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/getQueryLogs", Description: "获取数据集查询日志", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/parseSQL", Description: "解析只读 SQL 参数", ApiGroup: "数据集", Method: "POST"},
		{Path: "/dataset/updateDatasetFields", Description: "更新数据集字段", ApiGroup: "数据集", Method: "PUT"},
		{Path: "/dataset/updateDatasetParameters", Description: "更新数据集参数", ApiGroup: "数据集", Method: "PUT"},
		{Path: "/dataset/updateDatasetGrants", Description: "更新数据集授权", ApiGroup: "数据集", Method: "PUT"},

		// 数据看板
		{Path: "/dashboard/createDashboard", Description: "创建看板", ApiGroup: "数据看板", Method: "POST"},
		{Path: "/dashboard/updateDashboard", Description: "更新看板", ApiGroup: "数据看板", Method: "PUT"},
		{Path: "/dashboard/deleteDashboard", Description: "删除看板", ApiGroup: "数据看板", Method: "DELETE"},
		{Path: "/dashboard/getDashboardList", Description: "获取看板列表", ApiGroup: "数据看板", Method: "GET"},
		{Path: "/dashboard/findDashboard", Description: "获取看板详情", ApiGroup: "数据看板", Method: "GET"},
		{Path: "/dashboard/runDashboard", Description: "执行看板", ApiGroup: "数据看板", Method: "POST"},
		{Path: "/dashboard/runPanel", Description: "执行图表", ApiGroup: "数据看板", Method: "POST"},
		{Path: "/dashboard/previewPanel", Description: "预览图表", ApiGroup: "数据看板", Method: "POST"},
		{Path: "/dashboard/getDashboardConfig", Description: "获取看板运行配置", ApiGroup: "数据看板", Method: "GET"},
		{Path: "/dashboard/updateDashboardConfig", Description: "更新看板运行配置", ApiGroup: "数据看板", Method: "PUT"},

		// 自定义报表
		{Path: "/report/createReport", Description: "创建报表", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/updateReport", Description: "更新报表", ApiGroup: "自定义报表", Method: "PUT"},
		{Path: "/report/deleteReport", Description: "删除报表", ApiGroup: "自定义报表", Method: "DELETE"},
		{Path: "/report/publishReport", Description: "发布报表", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/setReportEnabled", Description: "启停报表", ApiGroup: "自定义报表", Method: "PUT"},
		{Path: "/report/rollbackReport", Description: "回滚报表", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/getReportList", Description: "获取报表列表", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/findReport", Description: "获取报表详情", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/previewReport", Description: "预览报表", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/createExport", Description: "创建报表导出任务", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/cancelRun", Description: "取消报表任务", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/getRunList", Description: "获取报表任务列表", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/findRun", Description: "获取报表任务详情", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/downloadArtifact", Description: "下载报表文件", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/saveSchedule", Description: "保存报表调度", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/deleteSchedule", Description: "删除报表调度", ApiGroup: "自定义报表", Method: "DELETE"},
		{Path: "/report/getScheduleList", Description: "获取报表调度", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/copyReport", Description: "复制报表", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/getRevisionList", Description: "获取报表版本", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/getReportConfig", Description: "获取报表运行配置", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/updateReportConfig", Description: "更新报表运行配置", ApiGroup: "自定义报表", Method: "PUT"},

		// 自定义表单
		{Path: "/customForm/definition", Description: "创建自定义表单", ApiGroup: "自定义表单", Method: "POST"},
		{Path: "/customForm/definition", Description: "保存自定义表单", ApiGroup: "自定义表单", Method: "PUT"},
		{Path: "/customForm/definition", Description: "获取自定义表单详情", ApiGroup: "自定义表单", Method: "GET"},
		{Path: "/customForm/definitions", Description: "获取自定义表单列表", ApiGroup: "自定义表单", Method: "GET"},
		{Path: "/customForm/publish", Description: "发布自定义表单", ApiGroup: "自定义表单", Method: "POST"},
		{Path: "/customForm/versions", Description: "获取自定义表单版本", ApiGroup: "自定义表单", Method: "GET"},
		{Path: "/customForm/activateVersion", Description: "切换自定义表单版本", ApiGroup: "自定义表单", Method: "POST"},
		{Path: "/customForm/archive", Description: "归档自定义表单", ApiGroup: "自定义表单", Method: "PUT"},
		{Path: "/customForm/runtime", Description: "获取已发布表单", ApiGroup: "自定义表单", Method: "GET"},
		{Path: "/customForm/submissions", Description: "提交自定义表单", ApiGroup: "自定义表单", Method: "POST"},
		{Path: "/customForm/submissions", Description: "获取表单提交记录", ApiGroup: "自定义表单", Method: "GET"},
		{Path: "/customForm/submission", Description: "获取表单提交详情", ApiGroup: "自定义表单", Method: "GET"},
		{Path: "/customForm/submissions/export", Description: "导出表单提交记录", ApiGroup: "自定义表单", Method: "GET"},
	}
}

func licenseCasbinRules() []adapter.CasbinRule {
	apis := licenseAPIEntities()
	rules := make([]adapter.CasbinRule, 0, len(apis))
	for _, api := range apis {
		rules = append(rules, adapter.CasbinRule{
			Ptype: "p",
			V0:    "888",
			V1:    api.Path,
			V2:    api.Method,
		})
	}
	return rules
}
