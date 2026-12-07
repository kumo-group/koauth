package api

import "github.com/kumo-group/koauth/plugin/dashboard/service"

var (
	Api              = new(api)
	dashboardService = service.Service.Dashboard
	configService    = service.Service.Config
)

type api struct {
	Dashboard dashboardAPI
}
