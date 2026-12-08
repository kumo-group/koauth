package api

import (
	"github.com/gin-gonic/gin"
	komw "github.com/kumo-group/koauth/plugin/koauth/middleware"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"github.com/kumo-group/koauth/plugin/koauth/service"
)

type permissionAPI struct{}

func (a *permissionAPI) Register(c *gin.Context) {
	appID, ok := komw.CurrentAppID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidClient, "invalid client", nil)
		return
	}
	var req kreq.RegisterPermissionRequest
	if !bindJSON(c, &req) {
		return
	}
	_ = req.AppID
	row, err := service.Service.Permission.Register(c.Request.Context(), appID, req.Code, req.Name, req.Description)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, row)
}

func (a *permissionAPI) List(c *gin.Context) {
	appID, ok := komw.CurrentAppID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidClient, "invalid client", nil)
		return
	}
	_ = c.Query("app_id")
	rows, err := service.Service.Permission.List(c.Request.Context(), appID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, rows)
}

func (a *permissionAPI) Update(c *gin.Context) {
	appID, ok := komw.CurrentAppID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidClient, "invalid client", nil)
		return
	}
	var req kreq.UpdatePermissionRequest
	if !bindJSON(c, &req) {
		return
	}
	if req.Code != "" && req.Code != c.Param("code") {
		response.Fail(c, 400, response.CodeInvalidRequest, "permission code cannot change", map[string]string{"field": "code"})
		return
	}
	_ = req.AppID
	row, err := service.Service.Permission.Update(c.Request.Context(), appID, c.Param("code"), req.Name, req.Description)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, row)
}

func (a *permissionAPI) Disable(c *gin.Context) {
	appID, ok := komw.CurrentAppID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidClient, "invalid client", nil)
		return
	}
	_ = c.Query("app_id")
	row, err := service.Service.Permission.Disable(c.Request.Context(), appID, c.Param("code"))
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, row)
}

func (a *permissionAPI) AdminRegister(c *gin.Context) {
	appID, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req kreq.RegisterPermissionRequest
	if !bindJSON(c, &req) {
		return
	}
	name := req.Name
	if name == "" {
		name = req.Code
	}
	row, err := service.Service.Permission.Register(c.Request.Context(), appID, req.Code, name, req.Description)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, row)
}

func (a *permissionAPI) AdminList(c *gin.Context) {
	appID, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	rows, err := service.Service.Permission.List(c.Request.Context(), appID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, rows)
}
