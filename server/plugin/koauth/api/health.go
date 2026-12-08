package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/plugin/koauth/response"
)

type healthAPI struct{}

func (a *healthAPI) Health(c *gin.Context) {
	response.OK(c, nil)
}
