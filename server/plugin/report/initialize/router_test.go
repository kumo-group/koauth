package initialize

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
	"github.com/stretchr/testify/require"
)

func TestRouterRegistersReportEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	global.KMA_CONFIG.System.RouterPrefix = "/api"
	engine := gin.New()
	Router(engine)
	routes := make(map[string]struct{})
	for _, route := range engine.Routes() {
		routes[route.Method+" "+route.Path] = struct{}{}
	}
	for _, route := range []string{
		"POST /api/report/createReport", "PUT /api/report/updateReport", "DELETE /api/report/deleteReport",
		"POST /api/report/publishReport", "POST /api/report/previewReport", "POST /api/report/createExport",
		"GET /api/report/getRunList", "GET /api/report/downloadArtifact", "POST /api/report/saveSchedule",
		"GET /api/report/getScheduleList",
		"GET /api/report/getReportConfig", "PUT /api/report/updateReportConfig",
	} {
		_, exists := routes[route]
		require.Truef(t, exists, "missing route %s", route)
	}
}
