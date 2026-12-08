package api

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	hostreq "github.com/kumo-group/koauth/model/request"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	komw "github.com/kumo-group/koauth/plugin/koauth/middleware"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"github.com/kumo-group/koauth/plugin/koauth/service"
)

type grantAPI struct{}

func (a *grantAPI) Mine(c *gin.Context) {
	userID, ok := komw.CurrentUserID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidCredentials, "invalid credentials", nil)
		return
	}
	rows, err := service.Service.Grant.ListByUser(c.Request.Context(), userID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, rows)
}

func (a *grantAPI) List(c *gin.Context) {
	userID, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	rows, err := service.Service.Grant.ListByUser(c.Request.Context(), userID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, rows)
}

func (a *grantAPI) Set(c *gin.Context) {
	userID, appID, ok := grantIDs(c)
	if !ok {
		return
	}
	var req kreq.SetGrantRequest
	if !bindJSON(c, &req) {
		return
	}
	row, err := service.Service.Grant.Set(c.Request.Context(), service.OperatorID(hostreq.GetUserID(c)), userID, appID, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, row)
}

func (a *grantAPI) Revoke(c *gin.Context) {
	userID, appID, ok := grantIDs(c)
	if !ok {
		return
	}
	row, err := service.Service.Grant.Revoke(c.Request.Context(), service.OperatorID(hostreq.GetUserID(c)), userID, appID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, row)
}

func grantIDs(c *gin.Context) (uuid.UUID, uuid.UUID, bool) {
	userID, ok := pathUUID(c, "id")
	if !ok {
		return uuid.UUID{}, uuid.UUID{}, false
	}
	appID, err := uuid.Parse(c.Param("app_id"))
	if err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid app id", map[string]string{"field": "app_id"})
		return uuid.UUID{}, uuid.UUID{}, false
	}
	return userID, appID, true
}
