package api

import "github.com/kumo-group/koauth/plugin/dataset/service"

var (
	Api            = new(api)
	datasetService = service.Service.Dataset
)

type api struct {
	Dataset datasetAPI
}
