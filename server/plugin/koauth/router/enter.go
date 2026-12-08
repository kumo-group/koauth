package router

import "github.com/kumo-group/koauth/plugin/koauth/api"

var (
	Router    = new(routerGroup)
	apiHealth = api.Api.Health
	apiUser   = api.Api.User
	apiApp        = api.Api.App
	apiPermission = api.Api.Permission
	apiGrant      = api.Api.Grant
	apiOAuth      = api.Api.OAuth
)

type routerGroup struct {
	Health healthRouter
	User   userRouter
	App    appRouter
	OAuth  oauthRouter
}
