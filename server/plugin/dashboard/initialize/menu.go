package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) {
	utils.RegisterMenus(menuEntities()...)
}

func menuEntities() []system.SysBaseMenu {
	return []system.SysBaseMenu{
		{
			ParentId: 0, Path: "dashboardCenter", Name: "dashboardCenter", Component: "view/routerHolder.vue", Sort: 89,
			Meta: system.Meta{Title: "看板中心", Icon: "odometer"},
		},
		{
			Path: "visualDashboard", Name: "visualDashboard", Component: "plugin/dashboard/view/index.vue", Sort: 3,
			Meta: system.Meta{Title: "数据看板", Icon: "odometer"}, MenuBtn: dashboardMenuButtons(),
		},
		{
			Path: "dashboardConfig", Name: "dashboardConfig", Component: "plugin/dashboard/view/config.vue", Sort: 30,
			Meta: system.Meta{Title: "看板配置", Icon: "config-kma"},
		},
	}
}

func dashboardMenuButtons() []system.SysBaseMenuBtn {
	return []system.SysBaseMenuBtn{
		{Name: "dashboardCreate", Desc: "新建看板"},
		{Name: "dashboardEdit", Desc: "编辑看板与图表"},
		{Name: "dashboardManage", Desc: "删除看板与管理授权"},
	}
}
