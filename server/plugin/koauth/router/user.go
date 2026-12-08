package router

import (
	"github.com/gin-gonic/gin"
	komw "github.com/kumo-group/koauth/plugin/koauth/middleware"
)

type userRouter struct{}

func (r *userRouter) Init(public, private *gin.RouterGroup) {
	public.POST("/oauth/user/register/code", apiUser.SendRegisterCode)
	public.POST("/oauth/user/register", apiUser.Register)
	public.POST("/oauth/user/login", apiUser.Login)
	public.POST("/oauth/user/password/reset/code", apiUser.SendResetCode)
	public.POST("/oauth/user/password/reset", apiUser.ResetPassword)

	authed := public.Group("")
	authed.Use(komw.UserAuth())
	authed.GET("/oauth/user/me", apiUser.Me)
	authed.PUT("/oauth/user/me", apiUser.UpdateMe)
	authed.PUT("/oauth/user/me/password", apiUser.ChangePassword)
	authed.POST("/oauth/user/logout", apiUser.Logout)
	authed.GET("/oauth/user/me/grants", apiGrant.Mine)

	private.GET("/oauth/user/list", apiUser.List)
	private.GET("/oauth/user/:id", apiUser.Get)
	private.POST("/oauth/user/audit", apiUser.Audit)
	private.POST("/oauth/user/:id/disable", apiUser.Disable)
	private.POST("/oauth/user/:id/enable", apiUser.Enable)
	private.GET("/oauth/user/:id/grants", apiGrant.List)
	private.PUT("/oauth/user/:id/grants/:app_id", apiGrant.Set)
	private.DELETE("/oauth/user/:id/grants/:app_id", apiGrant.Revoke)
}
