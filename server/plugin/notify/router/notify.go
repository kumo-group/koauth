package router

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/middleware"
)

type notifyRouter struct{}

// Init 注册通知中心路由。
//
// SSE 流式接口单独分组：它绝不能套 OperationRecord 或任何超时中间件，
// 否则常驻连接会被掐断（见 utils/sse/hub.go Stream 的注释）。
func (r *notifyRouter) Init(_ *gin.RouterGroup, private *gin.RouterGroup) {
	{
		group := private.Group("notify").Use(middleware.OperationRecord())
		group.POST("inbox/markRead", apiInbox.MarkRead)
		group.POST("inbox/markAllRead", apiInbox.MarkAllRead)
		group.DELETE("inbox/remove", apiInbox.Remove)
		group.POST("message/recall", apiInbox.Recall)

		group.POST("template", apiTemplate.Create)
		group.PUT("template", apiTemplate.Update)
		group.DELETE("template", apiTemplate.Delete)
		group.POST("template/test", apiTemplate.Test)

		group.POST("channel", apiChannel.Create)
		group.PUT("channel", apiChannel.Update)
		group.DELETE("channel", apiChannel.Delete)
		group.POST("channel/test", apiChannel.Test)

		group.PUT("preference/updateMy", apiPreference.UpdateMy)
		group.POST("delivery/resend", apiDelivery.Resend)
		group.PUT("config", apiConfig.Update)
	}
	{
		group := private.Group("notify")
		group.GET("inbox/getMyList", apiInbox.GetMyList)
		group.GET("inbox/getMyUnreadCount", apiInbox.GetMyUnreadCount)
		group.GET("template", apiTemplate.Get)
		group.GET("templates", apiTemplate.List)
		group.POST("template/preview", apiTemplate.Preview)
		group.GET("template/test-form", apiTemplate.TestForm)
		group.GET("meta", apiTemplate.GetMeta)
		group.GET("channels", apiChannel.List)
		group.GET("preference/getMy", apiPreference.GetMy)
		group.GET("deliveries", apiDelivery.List)
		group.GET("config", apiConfig.Get)
	}
	{
		group := private.Group("notify")
		group.GET("stream", apiInbox.Stream)
	}
}
