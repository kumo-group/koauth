package router

import "github.com/kumo-group/koauth/plugin/flow/api"

var (
	Router        = new(router)
	apiFlow       = api.Api.Flow
	apiTask       = api.Api.Task
	apiWork       = api.Api.Work
	apiAdmin      = api.Api.Admin
	apiDelegation = api.Api.Delegation
	apiCheckup    = api.Api.Checkup
)

type router struct{ Flow flow }
