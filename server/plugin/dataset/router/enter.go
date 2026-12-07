package router

import "github.com/kumo-group/koauth/plugin/dataset/api"

var (
	Router     = new(router)
	datasetAPI = api.Api.Dataset
)

type router struct {
	Dataset datasetRouter
}
