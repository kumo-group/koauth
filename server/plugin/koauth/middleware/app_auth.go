package middleware

import (
	"encoding/base64"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"github.com/kumo-group/koauth/plugin/koauth/service"
)

const (
	CtxAppID    = "koauth_app_id"
	CtxClientID = "koauth_client_id"
)

func AppAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientID, secret, ok := basicClient(c.GetHeader("Authorization"))
		if !ok {
			response.Fail(c, 401, response.CodeInvalidClient, "invalid client", nil)
			c.Abort()
			return
		}
		db := global.KMA_DB.WithContext(c.Request.Context())
		app, client, err := service.Service.App.Authenticate(db, clientID, secret)
		if err != nil {
			writeAppError(c, err)
			c.Abort()
			return
		}
		c.Set(CtxAppID, app.ID.String())
		c.Set(CtxClientID, client.ClientID)
		c.Next()
	}
}

func basicClient(header string) (string, string, bool) {
	const prefix = "Basic "
	if !strings.HasPrefix(header, prefix) {
		return "", "", false
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(header[len(prefix):]))
	if err != nil {
		return "", "", false
	}
	clientID, secret, ok := strings.Cut(string(raw), ":")
	if !ok || clientID == "" || secret == "" {
		return "", "", false
	}
	return clientID, secret, true
}

func CurrentAppID(c *gin.Context) (uuid.UUID, bool) {
	value, ok := c.Get(CtxAppID)
	if !ok {
		return uuid.UUID{}, false
	}
	id, err := uuid.Parse(value.(string))
	if err != nil {
		return uuid.UUID{}, false
	}
	return id, true
}

func CurrentClientID(c *gin.Context) (string, bool) {
	value, ok := c.Get(CtxClientID)
	if !ok {
		return "", false
	}
	id, ok := value.(string)
	return id, ok && id != ""
}

func writeAppError(c *gin.Context, err error) {
	be, ok := err.(*service.Error)
	if !ok {
		response.Fail(c, 500, response.CodeInternalError, "internal error", nil)
		return
	}
	status := 400
	switch be.Code {
	case response.CodeInvalidClient:
		status = 401
	case response.CodeAppDisabled:
		status = 403
	case response.CodeInternalError:
		status = 500
	}
	response.Fail(c, status, be.Code, be.Message, be.Details)
}
