package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"github.com/kumo-group/koauth/plugin/koauth/service"
)

const (
	CtxUserID    = "koauth_user_id"
	CtxSessionID = "koauth_session_id"
)

func UserAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			response.Fail(c, 401, response.CodeInvalidCredentials, "invalid credentials", nil)
			c.Abort()
			return
		}
		db := global.KMA_DB.WithContext(c.Request.Context())
		user, session, err := service.Service.Session.Authenticate(db, token)
		if err != nil {
			writeServiceError(c, err)
			c.Abort()
			return
		}
		c.Set(CtxUserID, user.ID.String())
		c.Set(CtxSessionID, session.ID.String())
		c.Next()
	}
}

func bearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(prefix):])
	if token == "" {
		return "", false
	}
	return token, true
}

func CurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	value, ok := c.Get(CtxUserID)
	if !ok {
		return uuid.UUID{}, false
	}
	id, err := uuid.Parse(value.(string))
	if err != nil {
		return uuid.UUID{}, false
	}
	return id, true
}

func CurrentSessionID(c *gin.Context) (uuid.UUID, bool) {
	value, ok := c.Get(CtxSessionID)
	if !ok {
		return uuid.UUID{}, false
	}
	id, err := uuid.Parse(value.(string))
	if err != nil {
		return uuid.UUID{}, false
	}
	return id, true
}

func writeServiceError(c *gin.Context, err error) {
	be, ok := err.(*service.Error)
	if !ok {
		response.Fail(c, 500, response.CodeInternalError, "internal error", nil)
		return
	}
	response.Fail(c, statusOf(be.Code), be.Code, be.Message, be.Details)
}

func statusOf(code string) int {
	switch code {
	case response.CodeInvalidCredentials:
		return 401
	case response.CodeUserPending, response.CodeUserRejected, response.CodeUserDisabled, response.CodePermissionDenied:
		return 403
	case response.CodeInternalError:
		return 500
	default:
		return 400
	}
}
