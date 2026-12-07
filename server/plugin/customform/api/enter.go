package api

import "github.com/kumo-group/koauth/plugin/customform/service"

var (
	Api         = new(apiGroup)
	serviceForm = service.Service.Form
)

type apiGroup struct {
	Form formAPI
}
