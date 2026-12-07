package dashboard

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	interfaces "github.com/kumo-group/koauth/pkg/plugin/v2"
	"github.com/kumo-group/koauth/plugin/dashboard/initialize"
	dashboardService "github.com/kumo-group/koauth/plugin/dashboard/service"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	initialize.Gorm(ctx)
	if err := dashboardService.Service.Config.Load(ctx); err != nil {
		panic(fmt.Sprintf("dashboard runtime config load failed: %v", err))
	}
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
	dashboardService.Service.Config.StartReloader(ctx)
}
