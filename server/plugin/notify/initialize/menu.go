package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

const (
	notifyBellIcon       = "Bell"
	notifyPreferenceIcon = "Operation"
	notifyDeliveryIcon   = "Promotion"
)

var managedMenuIcons = map[string]string{
	"notifyCenter":     notifyBellIcon,
	"notifyInbox":      notifyBellIcon,
	"notifyPreference": notifyPreferenceIcon,
	"notifyDelivery":   notifyDeliveryIcon,
}

func Menu(ctx context.Context) {
	utils.RegisterMenus(menuEntities()...)
}

func menuEntities() []system.SysBaseMenu {
	return []system.SysBaseMenu{
		{
			ParentId: 0, Path: "notifyCenter", Name: "notifyCenter", Component: "view/routerHolder.vue", Sort: 88,
			Meta: system.Meta{Title: "通知中心", Icon: notifyBellIcon},
		},
		{
			Path: "notifyInbox", Name: "notifyInbox", Component: "plugin/notify/view/inbox.vue", Sort: 1,
			Meta: system.Meta{Title: "我的消息", Icon: notifyBellIcon},
		},
		{
			Path: "notifyPreference", Name: "notifyPreference", Component: "plugin/notify/view/preference.vue", Sort: 2,
			Meta: system.Meta{Title: "通知偏好", Icon: notifyPreferenceIcon},
		},
		{
			Path: "notifyTemplate", Name: "notifyTemplate", Component: "plugin/notify/view/template.vue", Sort: 3,
			Meta: system.Meta{Title: "消息模板", Icon: "file-chart-column-kma"},
		},
		{
			Path: "notifyChannel", Name: "notifyChannel", Component: "plugin/notify/view/channel.vue", Sort: 4,
			Meta: system.Meta{Title: "通道配置", Icon: "connection"},
		},
		{
			Path: "notifyDelivery", Name: "notifyDelivery", Component: "plugin/notify/view/delivery.vue", Sort: 5,
			Meta: system.Meta{Title: "投递审计", Icon: notifyDeliveryIcon},
		},
		{
			Path: "notifyConfig", Name: "notifyConfig", Component: "plugin/notify/view/config.vue", Sort: 6,
			Meta: system.Meta{Title: "运行配置", Icon: "config-kma"},
		},
	}
}
