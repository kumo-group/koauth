package api

import (
	"encoding/base64"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	komw "github.com/kumo-group/koauth/plugin/koauth/middleware"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"github.com/kumo-group/koauth/plugin/koauth/service"
)

type oauthAPI struct{}

func (a *oauthAPI) Preview(c *gin.Context) {
	userID, ok := komw.CurrentUserID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidCredentials, "invalid credentials", nil)
		return
	}
	var req kreq.AuthorizeRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "query"})
		return
	}
	consent, err := service.Service.OAuth.AuthorizePreview(c.Request.Context(), userID, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, consent)
}

func (a *oauthAPI) Consent(c *gin.Context) {
	userID, ok := komw.CurrentUserID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidCredentials, "invalid credentials", nil)
		return
	}
	var sessionPtr *uuid.UUID
	if sessionID, ok := komw.CurrentSessionID(c); ok {
		sessionPtr = &sessionID
	}
	var req kreq.AuthorizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "body"})
		return
	}
	issued, err := service.Service.OAuth.Authorize(c.Request.Context(), userID, sessionPtr, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, issued)
}

func (a *oauthAPI) Token(c *gin.Context) {
	var req kreq.TokenRequest
	if err := c.ShouldBind(&req); err != nil {
		writeProtocol(c, 400, "invalid_request", "invalid request")
		return
	}
	clientID, secret := req.ClientID, req.ClientSecret
	if id, value, ok := basicClient(c.GetHeader("Authorization")); ok {
		clientID, secret = id, value
	}
	issued, err := service.Service.Token.Exchange(c.Request.Context(), clientID, secret, req)
	if err != nil {
		var pe *service.ProtocolError
		if errors.As(err, &pe) {
			writeProtocol(c, pe.Status, pe.ErrorCode, pe.Description)
			return
		}
		writeProtocol(c, 500, "server_error", "server error")
		return
	}
	c.JSON(200, issued)
}

func (a *oauthAPI) JWKS(c *gin.Context) {
	doc, err := service.Service.Token.JWKS()
	if err != nil {
		var pe *service.ProtocolError
		if errors.As(err, &pe) {
			writeProtocol(c, pe.Status, pe.ErrorCode, pe.Description)
			return
		}
		writeProtocol(c, 500, "server_error", "server error")
		return
	}
	c.JSON(200, doc)
}

func (a *oauthAPI) Introspect(c *gin.Context) {
	clientID, secret, req, ok := clientTokenRequest(c)
	if !ok {
		return
	}
	doc, err := service.Service.Token.Introspect(c.Request.Context(), clientID, secret, req.Token, req.TokenTypeHint)
	if err != nil {
		writeTokenErr(c, err)
		return
	}
	c.JSON(200, doc)
}

func (a *oauthAPI) Revoke(c *gin.Context) {
	clientID, secret, req, ok := clientTokenRequest(c)
	if !ok {
		return
	}
	if err := service.Service.Token.Revoke(c.Request.Context(), clientID, secret, req.Token, req.TokenTypeHint); err != nil {
		writeTokenErr(c, err)
		return
	}
	c.Status(200)
}

func (a *oauthAPI) UserInfo(c *gin.Context) {
	token, ok := bearer(c.GetHeader("Authorization"))
	if !ok {
		writeProtocol(c, 401, "invalid_token", "invalid token")
		return
	}
	info, err := service.Service.Token.UserInfo(c.Request.Context(), token)
	if err != nil {
		writeTokenErr(c, err)
		return
	}
	c.JSON(200, info)
}

func (a *oauthAPI) Discovery(c *gin.Context) {
	doc, err := service.Service.Token.Discovery()
	if err != nil {
		writeTokenErr(c, err)
		return
	}
	c.JSON(200, doc)
}

func clientTokenRequest(c *gin.Context) (string, string, kreq.IntrospectRequest, bool) {
	var req kreq.IntrospectRequest
	if err := c.ShouldBind(&req); err != nil || req.Token == "" {
		writeProtocol(c, 400, "invalid_request", "token required")
		return "", "", req, false
	}
	clientID, secret := req.ClientID, req.ClientSecret
	if id, value, ok := basicClient(c.GetHeader("Authorization")); ok {
		clientID, secret = id, value
	}
	if clientID == "" {
		writeProtocol(c, 401, "invalid_client", "invalid client")
		return "", "", req, false
	}
	return clientID, secret, req, true
}

func bearer(header string) (string, bool) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(prefix):])
	return token, token != ""
}

func writeTokenErr(c *gin.Context, err error) {
	var pe *service.ProtocolError
	if errors.As(err, &pe) {
		writeProtocol(c, pe.Status, pe.ErrorCode, pe.Description)
		return
	}
	writeProtocol(c, 500, "server_error", "server error")
}

func writeProtocol(c *gin.Context, status int, code, description string) {
	c.JSON(status, gin.H{"error": code, "error_description": description})
}

func basicClient(header string) (string, string, bool) {
	const prefix = "Basic "
	if len(header) <= len(prefix) || header[:len(prefix)] != prefix {
		return "", "", false
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(header[len(prefix):]))
	if err != nil {
		return "", "", false
	}
	clientID, secret, ok := strings.Cut(string(raw), ":")
	if !ok || clientID == "" {
		return "", "", false
	}
	return clientID, secret, true
}
