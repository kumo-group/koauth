package initialize

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/koauth/response"
)

func TestRouterRegistersHealth(t *testing.T) {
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
		"GET /api/koauth/health",
		"POST /api/oauth/user/register/code",
		"POST /api/oauth/user/register",
		"POST /api/oauth/user/login",
		"POST /api/oauth/user/password/reset/code",
		"POST /api/oauth/user/password/reset",
		"GET /api/oauth/user/me",
		"PUT /api/oauth/user/me",
		"PUT /api/oauth/user/me/password",
		"POST /api/oauth/user/logout",
		"GET /api/oauth/user/me/grants",
		"GET /api/oauth/user/list",
		"GET /api/oauth/user/:id",
		"POST /api/oauth/user/audit",
		"POST /api/oauth/user/:id/disable",
		"POST /api/oauth/user/:id/enable",
		"GET /api/oauth/user/:id/grants",
		"PUT /api/oauth/user/:id/grants/:app_id",
		"DELETE /api/oauth/user/:id/grants/:app_id",
		"POST /api/oauth/app",
		"GET /api/oauth/app/list",
		"GET /api/oauth/app/:id",
		"PUT /api/oauth/app/:id",
		"POST /api/oauth/app/:id/disable",
		"POST /api/oauth/app/:id/enable",
		"POST /api/oauth/app/:id/clients",
		"GET /api/oauth/app/:id/clients",
		"PUT /api/oauth/app/:id/clients/:client_id",
		"POST /api/oauth/app/:id/clients/:client_id/disable",
		"POST /api/oauth/app/:id/clients/:client_id/enable",
		"POST /api/oauth/app/:id/permissions",
		"GET /api/oauth/app/:id/permissions",
		"GET /api/oauth/app/me",
		"GET /api/oauth/app/clients",
		"POST /api/oauth/app/redirect/check",
		"POST /api/oauth/app/permissions",
		"GET /api/oauth/app/permissions",
		"PUT /api/oauth/app/permissions/:code",
		"DELETE /api/oauth/app/permissions/:code",
		"GET /api/oauth/authorize",
		"POST /api/oauth/authorize",
		"POST /api/oauth/token",
		"GET /api/oauth/jwks",
		"GET /api/.well-known/openid-configuration",
		"POST /api/oauth/introspect",
		"POST /api/oauth/revoke",
		"GET /api/oauth/userinfo",
	}
	for _, route := range want {
		if _, ok := routes[route]; !ok {
			t.Fatalf("missing route %s", route)
		}
	}

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/koauth/health", nil)
	engine.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	var body response.Body
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != response.CodeOK || body.Message != "ok" || body.Details != nil {
		t.Fatalf("body = %+v", body)
	}
}
