package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Api(_ context.Context) {
	utils.RegisterApis(
		system.SysApi{Path: "/oauth/user/list", Description: "Koauth 用户列表", ApiGroup: "Koauth", Method: "GET"},
		system.SysApi{Path: "/oauth/user/:id", Description: "Koauth 用户详情", ApiGroup: "Koauth", Method: "GET"},
		system.SysApi{Path: "/oauth/user/audit", Description: "审核 Koauth 用户", ApiGroup: "Koauth", Method: "POST"},
		system.SysApi{Path: "/oauth/user/:id/enable", Description: "启用 Koauth 用户", ApiGroup: "Koauth", Method: "POST"},
		system.SysApi{Path: "/oauth/user/:id/disable", Description: "停用 Koauth 用户", ApiGroup: "Koauth", Method: "POST"},
		system.SysApi{Path: "/oauth/user/:id/grants", Description: "Koauth 用户授权列表", ApiGroup: "Koauth", Method: "GET"},
		system.SysApi{Path: "/oauth/user/:id/grants/:app_id", Description: "设置 Koauth 用户授权", ApiGroup: "Koauth", Method: "PUT"},
		system.SysApi{Path: "/oauth/user/:id/grants/:app_id", Description: "撤销 Koauth 用户授权", ApiGroup: "Koauth", Method: "DELETE"},
		system.SysApi{Path: "/oauth/app", Description: "创建 Koauth 应用", ApiGroup: "Koauth", Method: "POST"},
		system.SysApi{Path: "/oauth/app/list", Description: "Koauth 应用列表", ApiGroup: "Koauth", Method: "GET"},
		system.SysApi{Path: "/oauth/app/:id", Description: "Koauth 应用详情", ApiGroup: "Koauth", Method: "GET"},
		system.SysApi{Path: "/oauth/app/:id", Description: "更新 Koauth 应用", ApiGroup: "Koauth", Method: "PUT"},
		system.SysApi{Path: "/oauth/app/:id/enable", Description: "启用 Koauth 应用", ApiGroup: "Koauth", Method: "POST"},
		system.SysApi{Path: "/oauth/app/:id/disable", Description: "停用 Koauth 应用", ApiGroup: "Koauth", Method: "POST"},
		system.SysApi{Path: "/oauth/app/:id/clients", Description: "创建 Koauth 客户端", ApiGroup: "Koauth", Method: "POST"},
		system.SysApi{Path: "/oauth/app/:id/clients", Description: "Koauth 客户端列表", ApiGroup: "Koauth", Method: "GET"},
		system.SysApi{Path: "/oauth/app/:id/clients/:client_id", Description: "更新 Koauth 客户端", ApiGroup: "Koauth", Method: "PUT"},
		system.SysApi{Path: "/oauth/app/:id/clients/:client_id/enable", Description: "启用 Koauth 客户端", ApiGroup: "Koauth", Method: "POST"},
		system.SysApi{Path: "/oauth/app/:id/clients/:client_id/disable", Description: "停用 Koauth 客户端", ApiGroup: "Koauth", Method: "POST"},
		system.SysApi{Path: "/oauth/app/:id/permissions", Description: "登记 Koauth 应用权限", ApiGroup: "Koauth", Method: "POST"},
		system.SysApi{Path: "/oauth/app/:id/permissions", Description: "Koauth 应用权限列表", ApiGroup: "Koauth", Method: "GET"},
	)
}
