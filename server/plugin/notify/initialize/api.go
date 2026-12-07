package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Api(_ context.Context) {
	utils.RegisterApis(
		system.SysApi{Path: "/notify/inbox/getMyList", Description: "获取我的站内信", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/inbox/getMyUnreadCount", Description: "获取我的未读数（建议选择）", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/inbox/markRead", Description: "标记站内信已读", ApiGroup: "通知中心", Method: "POST"},
		system.SysApi{Path: "/notify/inbox/markAllRead", Description: "全部标记已读", ApiGroup: "通知中心", Method: "POST"},
		system.SysApi{Path: "/notify/inbox/remove", Description: "移除站内信", ApiGroup: "通知中心", Method: "DELETE"},
		system.SysApi{Path: "/notify/message/recall", Description: "撤回消息", ApiGroup: "通知中心", Method: "POST"},
		system.SysApi{Path: "/notify/stream", Description: "订阅站内信实时推送（建议选择）", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/meta", Description: "获取通知枚举元数据", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/template", Description: "创建消息模板", ApiGroup: "通知中心", Method: "POST"},
		system.SysApi{Path: "/notify/template", Description: "更新消息模板", ApiGroup: "通知中心", Method: "PUT"},
		system.SysApi{Path: "/notify/template", Description: "删除消息模板", ApiGroup: "通知中心", Method: "DELETE"},
		system.SysApi{Path: "/notify/template", Description: "获取消息模板详情", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/templates", Description: "获取消息模板列表", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/template/preview", Description: "预览消息模板", ApiGroup: "通知中心", Method: "POST"},
		system.SysApi{Path: "/notify/template/test-form", Description: "获取消息模板测试表单", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/template/test", Description: "发送消息模板测试消息", ApiGroup: "通知中心", Method: "POST"},
		system.SysApi{Path: "/notify/channel", Description: "创建通知通道", ApiGroup: "通知中心", Method: "POST"},
		system.SysApi{Path: "/notify/channel", Description: "更新通知通道", ApiGroup: "通知中心", Method: "PUT"},
		system.SysApi{Path: "/notify/channel", Description: "删除通知通道", ApiGroup: "通知中心", Method: "DELETE"},
		system.SysApi{Path: "/notify/channels", Description: "获取通知通道列表", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/channel/test", Description: "测试通道连通性", ApiGroup: "通知中心", Method: "POST"},
		system.SysApi{Path: "/notify/preference/getMy", Description: "获取我的通知偏好", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/preference/updateMy", Description: "保存我的通知偏好", ApiGroup: "通知中心", Method: "PUT"},
		system.SysApi{Path: "/notify/deliveries", Description: "获取投递记录", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/delivery/resend", Description: "重发投递记录", ApiGroup: "通知中心", Method: "POST"},
		system.SysApi{Path: "/notify/config", Description: "获取通知运行配置", ApiGroup: "通知中心", Method: "GET"},
		system.SysApi{Path: "/notify/config", Description: "更新通知运行配置", ApiGroup: "通知中心", Method: "PUT"},
	)
}
