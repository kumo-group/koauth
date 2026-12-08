package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Menu(_ context.Context) {
	utils.RegisterMenus(
		system.SysBaseMenu{
			ParentId:  0,
			Path:      "koauth",
			Name:      "koauth",
			Component: "view/routerHolder.vue",
			Sort:      90,
			Meta:      system.Meta{Title: "Koauth", Icon: "role-kma"},
		},
		system.SysBaseMenu{
			Path:      "koauthUsers",
			Name:      "koauthUsers",
			Component: "plugin/koauth/view/users.vue",
			Sort:      1,
			Meta:      system.Meta{Title: "用户", Icon: "role-kma"},
		},
		system.SysBaseMenu{
			Path:      "koauthApps",
			Name:      "koauthApps",
			Component: "plugin/koauth/view/apps.vue",
			Sort:      2,
			Meta:      system.Meta{Title: "应用", Icon: "grid"},
		},
		system.SysBaseMenu{
			Path:      "koauthGrants",
			Name:      "koauthGrants",
			Component: "plugin/koauth/view/grants.vue",
			Sort:      3,
			Meta:      system.Meta{Title: "授权", Icon: "grid"},
		},
	)
}
