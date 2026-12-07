package initialize

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
)

func TestRouterRegistersCustomFormPrivateEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldPrefix := global.KMA_CONFIG.System.RouterPrefix
	global.KMA_CONFIG.System.RouterPrefix = "/api"
	t.Cleanup(func() {
		global.KMA_CONFIG.System.RouterPrefix = oldPrefix
	})
	engine := gin.New()
	Router(engine)

	routes := make(map[string]struct{})
	for _, route := range engine.Routes() {
		routes[route.Method+" "+route.Path] = struct{}{}
	}
	want := []string{
		"POST /api/customForm/definition",
		"PUT /api/customForm/definition",
		"GET /api/customForm/definition",
		"GET /api/customForm/definitions",
		"POST /api/customForm/publish",
		"GET /api/customForm/versions",
		"POST /api/customForm/activateVersion",
		"PUT /api/customForm/archive",
		"GET /api/customForm/runtime",
		"POST /api/customForm/submissions",
		"GET /api/customForm/submissions",
		"GET /api/customForm/submission",
		"GET /api/customForm/submissions/export",
	}
	for _, route := range want {
		if _, exists := routes[route]; !exists {
			t.Fatalf("route %s was not registered; got %#v", route, routes)
		}
	}
}
