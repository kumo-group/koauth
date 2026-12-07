package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/notify/service"
)

var (
	Api = new(apiGroup)

	serviceInbox      = service.Service.Inbox
	serviceTemplate   = service.Service.Template
	serviceChannel    = service.Service.Channel
	servicePreference = service.Service.Preference
	serviceDelivery   = service.Service.Delivery
	serviceConfig     = service.Service.Config
)

type apiGroup struct {
	Inbox      inboxAPI
	Template   templateAPI
	Channel    channelAPI
	Preference preferenceAPI
	Delivery   deliveryAPI
	Config     configAPI
}

// superAdminAuthorityID kumo-admin 约定的超级管理员角色
const superAdminAuthorityID uint = 888

func isAdmin(c *gin.Context) bool {
	return request.GetUserAuthorityId(c) == superAdminAuthorityID
}

func respond(c *gin.Context, data any, message string, err error) {
	if err != nil {
		fail(c, err)
		return
	}
	common.OkWithDetailed(data, message, c)
}

func fail(c *gin.Context, err error) {
	logger.WithCtx(c.Request.Context()).Mod("notify").Err(err).Error("通知中心请求失败")
	common.FailWithMessage(err.Error(), c)
}
