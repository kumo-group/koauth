package api

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	komw "github.com/kumo-group/koauth/plugin/koauth/middleware"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"github.com/kumo-group/koauth/plugin/koauth/service"
)

type appAPI struct{}

func (a *appAPI) Create(c *gin.Context) {
	var req kreq.CreateAppRequest
	if !bindJSON(c, &req) {
		return
	}
	app, err := service.Service.App.Create(c.Request.Context(), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, app)
}

func (a *appAPI) List(c *gin.Context) {
	var req kreq.AppSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "query"})
		return
	}
	page, err := service.Service.App.List(c.Request.Context(), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, page)
}

func (a *appAPI) Get(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	app, err := service.Service.App.Get(c.Request.Context(), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, app)
}

func (a *appAPI) Update(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req kreq.UpdateAppRequest
	if !bindJSON(c, &req) {
		return
	}
	app, err := service.Service.App.Update(c.Request.Context(), id, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, app)
}

func (a *appAPI) Disable(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	app, err := service.Service.App.Disable(c.Request.Context(), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, app)
}

func (a *appAPI) Enable(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	app, err := service.Service.App.Enable(c.Request.Context(), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, app)
}

func (a *appAPI) CreateClient(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req kreq.CreateClientRequest
	if !bindJSON(c, &req) {
		return
	}
	created, err := service.Service.App.CreateClient(c.Request.Context(), id, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, created)
}

func (a *appAPI) ListClients(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	rows, err := service.Service.App.ListClients(c.Request.Context(), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, rows)
}

func (a *appAPI) UpdateClient(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req kreq.UpdateClientRequest
	if !bindJSON(c, &req) {
		return
	}
	row, err := service.Service.App.UpdateClient(c.Request.Context(), id, c.Param("client_id"), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, row)
}

func (a *appAPI) DisableClient(c *gin.Context) {
	a.setClient(c, true)
}

func (a *appAPI) EnableClient(c *gin.Context) {
	a.setClient(c, false)
}

func (a *appAPI) setClient(c *gin.Context, disable bool) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var row any
	var err error
	if disable {
		row, err = service.Service.App.DisableClient(c.Request.Context(), id, c.Param("client_id"))
	} else {
		row, err = service.Service.App.EnableClient(c.Request.Context(), id, c.Param("client_id"))
	}
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, row)
}

func (a *appAPI) Me(c *gin.Context) {
	_ = c.Query("app_id")
	id, ok := komw.CurrentAppID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidClient, "invalid client", nil)
		return
	}
	app, err := service.Service.App.Get(c.Request.Context(), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, app)
}

func (a *appAPI) OwnClients(c *gin.Context) {
	_ = c.Query("app_id")
	id, ok := komw.CurrentAppID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidClient, "invalid client", nil)
		return
	}
	rows, err := service.Service.App.ListClients(c.Request.Context(), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, rows)
}

func (a *appAPI) CheckRedirect(c *gin.Context) {
	clientID, ok := komw.CurrentClientID(c)
	appID, appOK := komw.CurrentAppID(c)
	if !ok || !appOK {
		response.Fail(c, 401, response.CodeInvalidClient, "invalid client", nil)
		return
	}
	var req kreq.RedirectCheckRequest
	if !bindJSON(c, &req) {
		return
	}
	rows, err := service.Service.App.ListClients(c.Request.Context(), appID)
	if err != nil {
		writeErr(c, err)
		return
	}
	for _, row := range rows {
		if row.ClientID == clientID {
			if err := service.Service.App.CheckRedirect(row, req.RedirectURI); err != nil {
				writeErr(c, err)
				return
			}
			response.OK(c, map[string]string{"redirect_uri": req.RedirectURI})
			return
		}
	}
	response.Fail(c, 401, response.CodeInvalidClient, "invalid client", nil)
}

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "body"})
		return false
	}
	return true
}

func pathUUID(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid id", map[string]string{"field": name})
		return uuid.UUID{}, false
	}
	return id, true
}
