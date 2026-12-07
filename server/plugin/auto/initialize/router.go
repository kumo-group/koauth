package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/middleware"
	"github.com/kumo-group/koauth/plugin/auto/router"
)

func Router(engine *gin.Engine) {
	InitializeRouter(engine)
}

func InitializeRouter(engine *gin.Engine) {
	public := engine.Group(global.KMA_CONFIG.System.RouterPrefix).Group("")
	private := engine.Group(global.KMA_CONFIG.System.RouterPrefix).Group("")
	private.Use(middleware.JWTAuth()).Use(middleware.MustChangePwdGuard()).Use(middleware.CasbinHandler()).Use(middleware.DataScope())

	router.RouterGroupApp.InitAutoCodeRouter(private, public)
	router.RouterGroupApp.InitAutoCodeHistoryRouter(private)
}
