package initialize

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
)

func TestRouterRegistersDashboardPrivateEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	global.KMA_CONFIG.System.RouterPrefix = "/api"
	engine := gin.New()
	Router(engine)

	routes := make(map[string]struct{})
	for _, route := range engine.Routes() {
		routes[route.Method+" "+route.Path] = struct{}{}
	}
	want := []string{
		"POST /api/dashboard/createDashboard",
		"PUT /api/dashboard/updateDashboard",
		"DELETE /api/dashboard/deleteDashboard",
		"GET /api/dashboard/getDashboardList",
		"GET /api/dashboard/findDashboard",
		"POST /api/dashboard/runDashboard",
		"POST /api/dashboard/runPanel",
		"POST /api/dashboard/previewPanel",
		"GET /api/dashboard/getDashboardConfig",
		"PUT /api/dashboard/updateDashboardConfig",
	}
	for _, route := range want {
		if _, exists := routes[route]; !exists {
			t.Fatalf("route %s was not registered; got %#v", route, routes)
		}
	}
}
