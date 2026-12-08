package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/middleware"
	"github.com/kumo-group/koauth/plugin/koauth/router"
)

func Router(engine *gin.Engine) {
	public := engine.Group(global.KMA_CONFIG.System.RouterPrefix).Group("")
	private := engine.Group(global.KMA_CONFIG.System.RouterPrefix).Group("")
	private.Use(middleware.JWTAuth()).Use(middleware.MustChangePwdGuard()).Use(middleware.CasbinHandler()).Use(middleware.DataScope())
	router.Router.Health.Init(public, private)
	router.Router.User.Init(public, private)
	router.Router.App.Init(public, private)
	router.Router.OAuth.Init(public, private)
}
