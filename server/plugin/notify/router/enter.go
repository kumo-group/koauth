package router

import "github.com/kumo-group/koauth/plugin/notify/api"

var (
	Router = new(routerGroup)

	apiInbox      = api.Api.Inbox
	apiTemplate   = api.Api.Template
	apiChannel    = api.Api.Channel
	apiPreference = api.Api.Preference
	apiDelivery   = api.Api.Delivery
	apiConfig     = api.Api.Config
)

type routerGroup struct {
	Notify notifyRouter
}
