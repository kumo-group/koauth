package initialize

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
)

func TestRouterRegistersDatasetPrivateEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	global.KMA_CONFIG.System.RouterPrefix = "/api"
	engine := gin.New()
	Router(engine)

	routes := make(map[string]struct{})
	for _, route := range engine.Routes() {
		routes[route.Method+" "+route.Path] = struct{}{}
	}
	want := []string{
		"POST /api/dataset/createDataset",
		"PUT /api/dataset/updateDataset",
		"DELETE /api/dataset/deleteDataset",
		"GET /api/dataset/getDatasetList",
		"GET /api/dataset/findDataset",
		"POST /api/dataset/publishDataset",
		"POST /api/dataset/testDataset",
		"GET /api/dataset/describeDataset",
		"POST /api/dataset/executeDataset",
		"GET /api/dataset/getTables",
		"GET /api/dataset/getColumns",
		"GET /api/dataset/getConnections",
		"GET /api/dataset/getQueryLogs",
		"POST /api/dataset/parseSQL",
		"PUT /api/dataset/updateDatasetFields",
		"PUT /api/dataset/updateDatasetParameters",
		"PUT /api/dataset/updateDatasetGrants",
	}
	for _, route := range want {
		if _, exists := routes[route]; !exists {
			t.Fatalf("route %s was not registered; got %#v", route, routes)
		}
	}
}
