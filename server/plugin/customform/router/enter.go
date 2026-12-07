package router

import "github.com/kumo-group/koauth/plugin/customform/api"

var (
	Router  = new(routerGroup)
	apiForm = api.Api.Form
)

type routerGroup struct {
	Form formRouter
}
