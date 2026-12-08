package router

import (
	"github.com/gin-gonic/gin"
	komw "github.com/kumo-group/koauth/plugin/koauth/middleware"
)

type oauthRouter struct{}

func (r *oauthRouter) Init(public, private *gin.RouterGroup) {
	_ = private
	public.POST("/oauth/token", apiOAuth.Token)
	public.GET("/oauth/jwks", apiOAuth.JWKS)
	public.GET("/.well-known/openid-configuration", apiOAuth.Discovery)
	public.POST("/oauth/introspect", apiOAuth.Introspect)
	public.POST("/oauth/revoke", apiOAuth.Revoke)
	public.GET("/oauth/userinfo", apiOAuth.UserInfo)
	authed := public.Group("")
	authed.Use(komw.UserAuth())
	authed.GET("/oauth/authorize", apiOAuth.Preview)
	authed.POST("/oauth/authorize", apiOAuth.Consent)
}
