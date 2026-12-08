package router

import (
	"github.com/gin-gonic/gin"
	komw "github.com/kumo-group/koauth/plugin/koauth/middleware"
)

type appRouter struct{}

func (r *appRouter) Init(public, private *gin.RouterGroup) {
	private.POST("/oauth/app", apiApp.Create)
	private.GET("/oauth/app/list", apiApp.List)
	private.GET("/oauth/app/:id", apiApp.Get)
	private.PUT("/oauth/app/:id", apiApp.Update)
	private.POST("/oauth/app/:id/disable", apiApp.Disable)
	private.POST("/oauth/app/:id/enable", apiApp.Enable)
	private.POST("/oauth/app/:id/clients", apiApp.CreateClient)
	private.GET("/oauth/app/:id/clients", apiApp.ListClients)
	private.PUT("/oauth/app/:id/clients/:client_id", apiApp.UpdateClient)
	private.POST("/oauth/app/:id/clients/:client_id/disable", apiApp.DisableClient)
	private.POST("/oauth/app/:id/clients/:client_id/enable", apiApp.EnableClient)
	private.POST("/oauth/app/:id/permissions", apiPermission.AdminRegister)
	private.GET("/oauth/app/:id/permissions", apiPermission.AdminList)

	authed := public.Group("")
	authed.Use(komw.AppAuth())
	authed.GET("/oauth/app/me", apiApp.Me)
	authed.GET("/oauth/app/clients", apiApp.OwnClients)
	authed.POST("/oauth/app/redirect/check", apiApp.CheckRedirect)
	authed.POST("/oauth/app/permissions", apiPermission.Register)
	authed.GET("/oauth/app/permissions", apiPermission.List)
	authed.PUT("/oauth/app/permissions/:code", apiPermission.Update)
	authed.DELETE("/oauth/app/permissions/:code", apiPermission.Disable)
}
