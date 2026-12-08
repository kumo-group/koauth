package router

import "github.com/gin-gonic/gin"

type healthRouter struct{}

func (r *healthRouter) Init(public, private *gin.RouterGroup) {
	_ = private
	public.GET("/koauth/health", apiHealth.Health)
}
