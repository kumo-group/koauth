package auto

import (
	"context"

	"github.com/gin-gonic/gin"
	interfaces "github.com/kumo-group/koauth/pkg/plugin/v2"
	"github.com/kumo-group/koauth/plugin/auto/initialize"
)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Dictionary(ctx)
	initialize.Gorm(ctx)
	initialize.Router(engine)
}
