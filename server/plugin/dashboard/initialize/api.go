package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	_ = ctx
	utils.RegisterApis(apiEntities()...)
}

func apiEntities() []system.SysApi {
	return []system.SysApi{
		system.SysApi{Path: "/dashboard/createDashboard", Description: "创建看板", ApiGroup: "数据看板", Method: "POST"},
		system.SysApi{Path: "/dashboard/updateDashboard", Description: "更新看板", ApiGroup: "数据看板", Method: "PUT"},
		system.SysApi{Path: "/dashboard/deleteDashboard", Description: "删除看板", ApiGroup: "数据看板", Method: "DELETE"},
		system.SysApi{Path: "/dashboard/getDashboardList", Description: "获取看板列表", ApiGroup: "数据看板", Method: "GET"},
		system.SysApi{Path: "/dashboard/findDashboard", Description: "获取看板详情", ApiGroup: "数据看板", Method: "GET"},
		system.SysApi{Path: "/dashboard/runDashboard", Description: "执行看板", ApiGroup: "数据看板", Method: "POST"},
		system.SysApi{Path: "/dashboard/runPanel", Description: "执行图表", ApiGroup: "数据看板", Method: "POST"},
		system.SysApi{Path: "/dashboard/previewPanel", Description: "预览图表", ApiGroup: "数据看板", Method: "POST"},
		system.SysApi{Path: "/dashboard/getDashboardConfig", Description: "获取看板运行配置", ApiGroup: "数据看板", Method: "GET"},
		system.SysApi{Path: "/dashboard/updateDashboardConfig", Description: "更新看板运行配置", ApiGroup: "数据看板", Method: "PUT"},
	}
}
