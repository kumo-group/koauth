package router

import (
	"github.com/kumo-group/koauth/router/example"
	"github.com/kumo-group/koauth/router/media"
	"github.com/kumo-group/koauth/router/system"
)

var RouterGroupApp = new(RouterGroup)

type RouterGroup struct {
	System  system.RouterGroup
	Example example.RouterGroup
	Media   media.RouterGroup
}
