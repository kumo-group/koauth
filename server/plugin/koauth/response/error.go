package response

import "github.com/gin-gonic/gin"

const (
	CodeOK                 = "ok"
	CodeInvalidRequest     = "invalid_request"
	CodeInvalidCredentials = "invalid_credentials"
	CodeEmailCodeInvalid   = "email_code_invalid"
	CodeEmailCodeExpired   = "email_code_expired"
	CodeUserPending        = "user_pending"
	CodeUserRejected       = "user_rejected"
	CodeUserDisabled       = "user_disabled"
	CodePermissionDenied   = "permission_denied"
	CodeAppDisabled        = "app_disabled"
	CodeGrantExpired       = "grant_expired"
	CodeInvalidClient      = "invalid_client"
	CodeInvalidGrant       = "invalid_grant"
	CodeInvalidScope       = "invalid_scope"
	CodeTokenExpired       = "token_expired"
	CodeTokenRevoked       = "token_revoked"
	CodeInternalError      = "internal_error"
)

type Body struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details"`
}

func OK(c *gin.Context, details any) {
	c.JSON(200, Body{Code: CodeOK, Message: "ok", Details: details})
}

func Fail(c *gin.Context, status int, code, message string, details any) {
	c.JSON(status, Body{Code: code, Message: message, Details: details})
}
