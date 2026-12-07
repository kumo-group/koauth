package report

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	interfaces "github.com/kumo-group/koauth/pkg/plugin/v2"
	"github.com/kumo-group/koauth/plugin/report/initialize"
	reportService "github.com/kumo-group/koauth/plugin/report/service"
)

var _ interfaces.Plugin = (*reportPlugin)(nil)

var Plugin = new(reportPlugin)

type reportPlugin struct{}

func init() { interfaces.Register(Plugin) }

func (p *reportPlugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	initialize.Gorm(ctx)
	if err := reportService.Service.Config.Load(ctx); err != nil {
		panic(fmt.Sprintf("report runtime config load failed: %v", err))
	}
	if err := reportService.CheckArtifactStorage(ctx); err != nil {
		panic(fmt.Sprintf("report artifact storage is unsafe or unavailable: %v", err))
	}
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
	reportService.Service.Config.StartReloader(ctx)
	reportService.CheckPDFRuntime(ctx)
	reportService.StartExportWorker(ctx)
	reportService.StartDeliveryWorker(ctx)
	reportService.StartScheduler(ctx)
}
