package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/pkg/plugin/v2"
	_ "github.com/kumo-group/koauth/plugin"
)

func PluginInitV2(group *gin.Engine, plugins ...plugin.Plugin) {
	for i := 0; i < len(plugins); i++ {
		plugins[i].Register(group)
	}
}
func bizPluginV2(engine *gin.Engine) {
	PluginInitV2(engine, plugin.Registered()...)
}
