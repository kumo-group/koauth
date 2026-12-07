package flow

import (
	"context"

	"github.com/gin-gonic/gin"
	interfaces "github.com/kumo-group/koauth/pkg/plugin/v2"
	"github.com/kumo-group/koauth/plugin/flow/initialize"
	"github.com/kumo-group/koauth/plugin/flow/service"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(group *gin.Engine) {
	ctx := context.Background()
	initialize.Viper()
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Dictionary(ctx)
	initialize.Gorm(ctx)
	initialize.Router(group)
	service.StartFlowConfigPolling(ctx)
	service.StartNotificationWorker(ctx)
	service.StartTimeoutWorker(ctx)
}
