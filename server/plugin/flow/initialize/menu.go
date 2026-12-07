package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	pluginUtils "github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) {
	entities := menuEntities()
	if err := upsertFlowMenus(ctx, entities); err != nil {
		return
	}
	// Keep plugin discovery metadata populated after the database is reconciled.
	pluginUtils.RegisterMenus(entities...)
}

func menuEntities() []system.SysBaseMenu {
	return []system.SysBaseMenu{
		{
			ParentId: 0, Path: "flowCenter", Name: "flowCenter", Component: "view/routerHolder.vue", Sort: 87,
			Meta: system.Meta{Title: "流程中心", Icon: "connection"},
		},
		{
			Path: "todo", Name: "flowTodo", Component: "plugin/flow/view/todo/index.vue", Sort: 1,
			Meta: system.Meta{Title: "我的待办", Icon: "list"}, MenuBtn: flowTaskButtons(),
		},
		{
			Path: "start", Name: "flowStart", Component: "plugin/flow/view/start/index.vue", Sort: 2,
			Meta: system.Meta{Title: "发起流程", Icon: "promotion"},
		},
		{
			Path: "work", Name: "flowWork", Component: "plugin/flow/view/work/index.vue", Sort: 3,
			Meta:    system.Meta{Title: "流程实例", Icon: "finished"},
			MenuBtn: []system.SysBaseMenuBtn{{Name: "flowWorkCancel", Desc: "终止流程实例"}},
		},
		{
			Path: "definition", Name: "flowDefinition", Component: "plugin/flow/view/definition/index.vue", Sort: 4,
			Meta: system.Meta{Title: "流程定义", Icon: "document"}, MenuBtn: flowDefinitionButtons(),
		},
		{
			Path: "checkup", Name: "flowCheckup", Component: "plugin/flow/view/checkup/index.vue", Sort: 5,
			Meta:    system.Meta{Title: "流程体检", Icon: "monitor"},
			MenuBtn: []system.SysBaseMenuBtn{{Name: "flowNotifyRetry", Desc: "重新补偿通知"}},
		},
		{
			Path: "config", Name: "flowConfig", Component: "plugin/flow/view/config/index.vue", Sort: 6,
			Meta:    system.Meta{Title: "运行配置", Icon: "config-kma"},
			MenuBtn: []system.SysBaseMenuBtn{{Name: "flowConfigUpdate", Desc: "更新运行配置"}},
		},
		{
			Path: "work/:workUUID", Name: "flowWorkDetail", Hidden: true, Component: "plugin/flow/view/work/detail.vue", Sort: 20,
			Meta: system.Meta{Title: "实例详情", ActiveName: "flowWork", Icon: "document"}, MenuBtn: flowWorkDetailButtons(),
		},
		{
			Path: "definition/:uuid", Name: "flowDefinitionDetail", Hidden: true, Component: "plugin/flow/view/definition/detail.vue", Sort: 21,
			Meta: system.Meta{Title: "定义详情", ActiveName: "flowDefinition", Icon: "document"}, MenuBtn: flowDefinitionButtons(),
		},
		{
			Path: "definition/:uuid/designer", Name: "flowDefinitionDesigner", Hidden: true, Component: "plugin/flow/view/definition/designer.vue", Sort: 22,
			Meta: system.Meta{Title: "流程设计", ActiveName: "flowDefinition", Icon: "edit"}, MenuBtn: flowDefinitionButtons(),
		},
		{
			Path: "delegation", Name: "flowDelegation", Hidden: true, Component: "plugin/flow/view/delegation/index.vue", Sort: 23,
			Meta: system.Meta{Title: "委托设置", ActiveName: "flowTodo", Icon: "connection"},
		},
		// One-version compatibility routes. Their components redirect to the new center pages.
		{Path: "flow", Name: "flow", Hidden: true, Component: "plugin/flow/view/flow.vue", Sort: 90, Meta: system.Meta{Title: "流程定义（兼容）", ActiveName: "flowDefinition"}},
		{Path: "flowSetting/:uuid", Name: "flowSetting", Hidden: true, Component: "plugin/flow/view/flowSetting.vue", Sort: 91, Meta: system.Meta{Title: "流程设计（兼容）", ActiveName: "flowDefinition"}},
		{Path: "flowTest/:workUUID", Name: "flowTest", Hidden: true, Component: "plugin/flow/view/flowTest.vue", Sort: 92, Meta: system.Meta{Title: "实例详情（兼容）", ActiveName: "flowWork"}},
		{Path: "flowTestList", Name: "flowTestList", Hidden: true, Component: "plugin/flow/view/flowTestList.vue", Sort: 93, Meta: system.Meta{Title: "流程实例（兼容）", ActiveName: "flowWork"}},
	}
}

func flowDefinitionButtons() []system.SysBaseMenuBtn {
	return []system.SysBaseMenuBtn{
		{Name: "flowCreate", Desc: "新建流程"},
		{Name: "flowEdit", Desc: "编辑流程"},
		{Name: "flowPublish", Desc: "发布流程"},
		{Name: "flowGrant", Desc: "管理对象授权"},
		{Name: "flowDelete", Desc: "删除流程"},
	}
}

func flowTaskButtons() []system.SysBaseMenuBtn {
	return []system.SysBaseMenuBtn{
		{Name: "flowTaskComplete", Desc: "办理任务"},
		{Name: "flowTaskTransfer", Desc: "转办任务"},
		{Name: "flowTaskAddSign", Desc: "加签任务"},
		{Name: "flowTaskCommentCc", Desc: "抄送留言"},
		{Name: "flowWorkWithdraw", Desc: "撤回流程"},
		{Name: "flowWorkUrge", Desc: "催办流程"},
	}
}

// flowWorkDetailButtons 覆盖实例详情页右上角的全部操作：
// 详情页同时支持任务操作和终止实例，按钮集合必须独立于列表页声明。
func flowWorkDetailButtons() []system.SysBaseMenuBtn {
	return append(flowTaskButtons(), system.SysBaseMenuBtn{Name: "flowWorkCancel", Desc: "终止流程实例"})
}
