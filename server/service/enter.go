package service

import (
	"github.com/kumo-group/koauth/service/example"
	"github.com/kumo-group/koauth/service/media"
	"github.com/kumo-group/koauth/service/system"
)

var ServiceGroupApp = new(ServiceGroup)

type ServiceGroup struct {
	SystemServiceGroup  system.ServiceGroup
	ExampleServiceGroup example.ServiceGroup
	MediaServiceGroup   media.ServiceGroup
}
