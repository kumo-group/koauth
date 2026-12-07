package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Menu(_ context.Context) {
	utils.RegisterMenus(menuEntities()...)
}

func menuEntities() []system.SysBaseMenu {
	return []system.SysBaseMenu{
		system.SysBaseMenu{
			ParentId: 0, Path: "customFormCenter", Name: "customFormCenter", Component: "view/routerHolder.vue", Sort: 89,
			Meta: system.Meta{Title: "表单中心", Icon: "customform-forms-kma"},
		},
		system.SysBaseMenu{
			Path: "customFormList", Name: "customFormList", Component: "plugin/customform/view/index.vue", Sort: 1,
			Meta: system.Meta{Title: "表单管理", Icon: "customform-forms-kma"},
		},
		system.SysBaseMenu{
			Path: "customFormEditor", Name: "customFormEditor", Hidden: true, Component: "plugin/customform/form/editor.vue", Sort: 2,
			Meta: system.Meta{Title: "表单设计", ActiveName: "customFormList"},
		},
		system.SysBaseMenu{
			Path: "customFormFill", Name: "customFormFill", Hidden: true, Component: "plugin/customform/view/fill.vue", Sort: 3,
			Meta: system.Meta{Title: "填写表单", ActiveName: "customFormList"},
		},
		system.SysBaseMenu{
			Path: "customFormSubmissions", Name: "customFormSubmissions", Hidden: true, Component: "plugin/customform/view/submissions.vue", Sort: 4,
			Meta: system.Meta{Title: "提交记录", ActiveName: "customFormList"},
		},
	}
}
