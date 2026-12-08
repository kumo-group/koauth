package koauth

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/plugin/koauth/initialize"
	interfaces "github.com/kumo-group/koauth/pkg/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	initialize.Viper()
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Gorm(ctx)
	initialize.Router(engine)
}
