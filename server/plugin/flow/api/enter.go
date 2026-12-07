package api

import "github.com/kumo-group/koauth/plugin/flow/service"

var (
	Api               = new(api)
	flowService       = service.Service.Flow
	taskService       = service.Service.Task
	workService       = service.Service.Work
	versionService    = service.Service.Version
	grantService      = service.Service.Grant
	configService     = service.Service.Config
	delegationService = service.Service.Delegation
	checkupService    = service.Service.Checkup
)

type api struct {
	Flow       FlowApi
	Task       TaskApi
	Work       WorkApi
	Admin      AdminApi
	Delegation DelegationApi
	Checkup    CheckupApi
}
