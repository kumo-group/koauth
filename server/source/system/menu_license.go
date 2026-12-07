package system

import (
	sysModel "github.com/kumo-group/koauth/model/system"
	"github.com/pkg/errors"
	"gorm.io/gorm"
)

func initializeBusinessMenus(db *gorm.DB) ([]sysModel.SysBaseMenu, error) {
	parentMenus := []sysModel.SysBaseMenu{
		{MenuLevel: 0, ParentId: 0, Path: "notifyCenter", Name: "notifyCenter", Component: "view/routerHolder.vue", Sort: 88, Meta: sysModel.Meta{Title: "通知中心", Icon: "Bell"}},
		{MenuLevel: 0, ParentId: 0, Path: "datasetCenter", Name: "datasetCenter", Component: "view/routerHolder.vue", Sort: 88, Meta: sysModel.Meta{Title: "数据中心", Icon: "wallet"}},
		{MenuLevel: 0, ParentId: 0, Path: "dashboardCenter", Name: "dashboardCenter", Component: "view/routerHolder.vue", Sort: 89, Meta: sysModel.Meta{Title: "看板中心", Icon: "odometer"}},
		{MenuLevel: 0, ParentId: 0, Path: "reportCenter", Name: "reportCenter", Component: "view/routerHolder.vue", Sort: 90, Meta: sysModel.Meta{Title: "报表中心", Icon: "data-analysis"}},
		{MenuLevel: 0, ParentId: 0, Path: "customFormCenter", Name: "customFormCenter", Component: "view/routerHolder.vue", Sort: 91, Meta: sysModel.Meta{Title: "表单中心", Icon: "customform-forms-kma"}},
		{MenuLevel: 0, ParentId: 0, Path: "flowGroup", Name: "flowGroup", Component: "view/routerHolder.vue", Sort: 1000, Meta: sysModel.Meta{Title: "流程管理", Icon: "school"}},
	}
	if err := db.Create(&parentMenus).Error; err != nil {
		return nil, errors.Wrap(err, sysModel.SysBaseMenu{}.TableName()+"业务父级菜单初始化失败!")
	}

	parentIDs := make(map[string]uint, len(parentMenus))
	for _, menu := range parentMenus {
		parentIDs[menu.Name] = menu.ID
	}

	childMenus := []sysModel.SysBaseMenu{
		// 通知中心
		{MenuLevel: 1, ParentId: parentIDs["notifyCenter"], Path: "notifyInbox", Name: "notifyInbox", Component: "plugin/notify/view/inbox.vue", Sort: 1, Meta: sysModel.Meta{Title: "我的消息", Icon: "Bell"}},
		{MenuLevel: 1, ParentId: parentIDs["notifyCenter"], Path: "notifyPreference", Name: "notifyPreference", Component: "plugin/notify/view/preference.vue", Sort: 2, Meta: sysModel.Meta{Title: "通知偏好", Icon: "Operation"}},
		{MenuLevel: 1, ParentId: parentIDs["notifyCenter"], Path: "notifyTemplate", Name: "notifyTemplate", Component: "plugin/notify/view/template.vue", Sort: 3, Meta: sysModel.Meta{Title: "消息模板", Icon: "file-chart-column-kma"}},
		{MenuLevel: 1, ParentId: parentIDs["notifyCenter"], Path: "notifyChannel", Name: "notifyChannel", Component: "plugin/notify/view/channel.vue", Sort: 4, Meta: sysModel.Meta{Title: "通道配置", Icon: "connection"}},
		{MenuLevel: 1, ParentId: parentIDs["notifyCenter"], Path: "notifyDelivery", Name: "notifyDelivery", Component: "plugin/notify/view/delivery.vue", Sort: 5, Meta: sysModel.Meta{Title: "投递审计", Icon: "Promotion"}},
		{MenuLevel: 1, ParentId: parentIDs["notifyCenter"], Path: "notifyConfig", Name: "notifyConfig", Component: "plugin/notify/view/config.vue", Sort: 6, Meta: sysModel.Meta{Title: "运行配置", Icon: "config-kma"}},

		// 流程管理
		{MenuLevel: 1, ParentId: parentIDs["flowGroup"], Path: "flow", Name: "flow", Component: "plugin/flow/view/flow.vue", Sort: 0, Meta: sysModel.Meta{Title: "流程列表", Icon: "school"}},
		{MenuLevel: 1, ParentId: parentIDs["flowGroup"], Path: "flowSetting/:uuid", Name: "flowSetting", Hidden: true, Component: "plugin/flow/view/flowSetting.vue", Sort: 1, Meta: sysModel.Meta{ActiveName: "flow", Title: "流程设计", Icon: "school"}},
		{MenuLevel: 1, ParentId: parentIDs["flowGroup"], Path: "flowTest/:workUUID", Name: "flowTest", Hidden: true, Component: "plugin/flow/view/flowTest.vue", Sort: 2, Meta: sysModel.Meta{ActiveName: "flowTestList", Title: "流转详情", Icon: "finished"}},
		{MenuLevel: 1, ParentId: parentIDs["flowGroup"], Path: "flowTestList", Name: "flowTestList", Component: "plugin/flow/view/flowTestList.vue", Sort: 3, Meta: sysModel.Meta{Title: "流转列表", Icon: "list"}},

		// 数据集
		{MenuLevel: 1, ParentId: parentIDs["datasetCenter"], Path: "dataset", Name: "dataset", Component: "plugin/dataset/view/index.vue", Sort: 1, Meta: sysModel.Meta{Title: "数据管理", Icon: "connection"}},
		{MenuLevel: 1, ParentId: parentIDs["datasetCenter"], Path: "datasetGuide", Name: "datasetGuide", Component: "plugin/dataset/view/guide.vue", Sort: 2, Meta: sysModel.Meta{Title: "使用说明", Icon: "file-code-2-kma"}},
		{MenuLevel: 1, ParentId: parentIDs["datasetCenter"], Path: "datasetEditor", Name: "datasetEditor", Hidden: true, Component: "plugin/dataset/form/editor.vue", Sort: 3, Meta: sysModel.Meta{Title: "数据编辑", ActiveName: "dataset"}},

		// 数据看板
		{MenuLevel: 1, ParentId: parentIDs["dashboardCenter"], Path: "visualDashboard", Name: "visualDashboard", Component: "plugin/dashboard/view/index.vue", Sort: 3, Meta: sysModel.Meta{Title: "数据看板", Icon: "odometer"}, MenuBtn: []sysModel.SysBaseMenuBtn{
			{Name: "dashboardCreate", Desc: "新建看板"},
			{Name: "dashboardEdit", Desc: "编辑看板与图表"},
			{Name: "dashboardManage", Desc: "删除看板与管理授权"},
		}},
		{MenuLevel: 1, ParentId: parentIDs["dashboardCenter"], Path: "dashboardConfig", Name: "dashboardConfig", Component: "plugin/dashboard/view/config.vue", Sort: 30, Meta: sysModel.Meta{Title: "看板配置", Icon: "config-kma"}},

		// 自定义报表
		{MenuLevel: 1, ParentId: parentIDs["reportCenter"], Path: "customReport", Name: "customReport", Component: "plugin/report/view/index.vue", Sort: 4, Meta: sysModel.Meta{Title: "报表设计", Icon: "data-analysis"}, MenuBtn: []sysModel.SysBaseMenuBtn{
			{Name: "reportCreate", Desc: "新建报表"},
			{Name: "reportEdit", Desc: "编辑报表"},
			{Name: "reportManage", Desc: "发布、删除和授权"},
			{Name: "reportExport", Desc: "导出报表"},
			{Name: "reportSchedule", Desc: "调度报表"},
		}},
		{MenuLevel: 1, ParentId: parentIDs["reportCenter"], Path: "reportConfig", Name: "reportConfig", Component: "plugin/report/view/config.vue", Sort: 40, Meta: sysModel.Meta{Title: "报表配置", Icon: "config-kma"}},

		// 自定义表单
		{MenuLevel: 1, ParentId: parentIDs["customFormCenter"], Path: "customFormList", Name: "customFormList", Component: "plugin/customform/view/index.vue", Sort: 1, Meta: sysModel.Meta{Title: "表单管理", Icon: "customform-forms-kma"}},
		{MenuLevel: 1, ParentId: parentIDs["customFormCenter"], Path: "customFormEditor", Name: "customFormEditor", Hidden: true, Component: "plugin/customform/form/editor.vue", Sort: 2, Meta: sysModel.Meta{Title: "表单设计", ActiveName: "customFormList"}},
		{MenuLevel: 1, ParentId: parentIDs["customFormCenter"], Path: "customFormFill", Name: "customFormFill", Hidden: true, Component: "plugin/customform/view/fill.vue", Sort: 3, Meta: sysModel.Meta{Title: "填写表单", ActiveName: "customFormList"}},
		{MenuLevel: 1, ParentId: parentIDs["customFormCenter"], Path: "customFormSubmissions", Name: "customFormSubmissions", Hidden: true, Component: "plugin/customform/view/submissions.vue", Sort: 4, Meta: sysModel.Meta{Title: "提交记录", ActiveName: "customFormList"}},
	}
	if err := db.Create(&childMenus).Error; err != nil {
		return nil, errors.Wrap(err, sysModel.SysBaseMenu{}.TableName()+"业务子菜单初始化失败!")
	}

	return append(parentMenus, childMenus...), nil
}
