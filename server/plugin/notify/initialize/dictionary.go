package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

// Dictionary 注册通知中心用到的字典，供前端下拉与筛选复用
func Dictionary(_ context.Context) {
	utils.RegisterDictionaries(
		system.SysDictionary{
			Name: "通知分类", Type: "notify_category", Status: boolPtr(true), Desc: "通知中心消息分类",
			SysDictionaryDetails: []system.SysDictionaryDetail{
				{Label: "系统通知", Value: model.CategorySystem, Status: boolPtr(true), Sort: 1},
				{Label: "待办", Value: model.CategoryTodo, Status: boolPtr(true), Sort: 2},
				{Label: "公告", Value: model.CategoryAnnounce, Status: boolPtr(true), Sort: 3},
				{Label: "告警", Value: model.CategoryAlert, Status: boolPtr(true), Sort: 4},
				{Label: "报表", Value: model.CategoryReport, Status: boolPtr(true), Sort: 5},
			},
		},
		system.SysDictionary{
			Name: "通知通道", Type: "notify_channel", Status: boolPtr(true), Desc: "通知中心投递通道",
			SysDictionaryDetails: []system.SysDictionaryDetail{
				{Label: "站内信", Value: model.ChannelInApp, Status: boolPtr(true), Sort: 1},
				{Label: "邮件", Value: model.ChannelEmail, Status: boolPtr(true), Sort: 2},
				{Label: "Webhook", Value: model.ChannelWebhook, Status: boolPtr(true), Sort: 3},
				{Label: "短信", Value: model.ChannelSMS, Status: boolPtr(true), Sort: 4},
			},
		},
		system.SysDictionary{
			Name: "投递状态", Type: "notify_delivery_status", Status: boolPtr(true), Desc: "通知投递状态",
			SysDictionaryDetails: []system.SysDictionaryDetail{
				{Label: "排队中", Value: model.DeliveryQueued, Status: boolPtr(true), Sort: 1},
				{Label: "投递中", Value: model.DeliveryRunning, Status: boolPtr(true), Sort: 2},
				{Label: "成功", Value: model.DeliverySuccess, Status: boolPtr(true), Sort: 3},
				{Label: "失败", Value: model.DeliveryFailed, Status: boolPtr(true), Sort: 4},
				{Label: "已抑制", Value: model.DeliverySuppressed, Status: boolPtr(true), Sort: 5},
			},
		},
	)
}

func boolPtr(value bool) *bool { return &value }
