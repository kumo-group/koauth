package api

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	hostreq "github.com/kumo-group/koauth/model/request"
	komw "github.com/kumo-group/koauth/plugin/koauth/middleware"
	kreq "github.com/kumo-group/koauth/plugin/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/koauth/response"
	"github.com/kumo-group/koauth/plugin/koauth/service"
)

type userAPI struct{}

func (a *userAPI) SendRegisterCode(c *gin.Context) {
	var req kreq.EmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "body"})
		return
	}
	if err := service.Service.User.SendRegisterCode(c.Request.Context(), req.Email); err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (a *userAPI) Register(c *gin.Context) {
	var req kreq.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "body"})
		return
	}
	user, err := service.Service.User.Register(c.Request.Context(), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, user)
}

func (a *userAPI) Login(c *gin.Context) {
	var req kreq.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "body"})
		return
	}
	result, err := service.Service.User.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, result)
}

func (a *userAPI) SendResetCode(c *gin.Context) {
	var req kreq.EmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "body"})
		return
	}
	if err := service.Service.User.SendResetCode(c.Request.Context(), req.Email); err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (a *userAPI) ResetPassword(c *gin.Context) {
	var req kreq.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "body"})
		return
	}
	if err := service.Service.User.ResetPassword(c.Request.Context(), req); err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (a *userAPI) Me(c *gin.Context) {
	userID, ok := komw.CurrentUserID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidCredentials, "invalid credentials", nil)
		return
	}
	user, err := service.Service.User.Me(c.Request.Context(), userID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, user)
}

func (a *userAPI) UpdateMe(c *gin.Context) {
	userID, ok := komw.CurrentUserID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidCredentials, "invalid credentials", nil)
		return
	}
	var req kreq.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "body"})
		return
	}
	user, err := service.Service.User.UpdateProfile(c.Request.Context(), userID, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, user)
}

func (a *userAPI) ChangePassword(c *gin.Context) {
	userID, ok := komw.CurrentUserID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidCredentials, "invalid credentials", nil)
		return
	}
	var req kreq.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "body"})
		return
	}
	if err := service.Service.User.ChangePassword(c.Request.Context(), userID, req.CurrentPassword, req.Password); err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (a *userAPI) Logout(c *gin.Context) {
	sessionID, ok := komw.CurrentSessionID(c)
	if !ok {
		response.Fail(c, 401, response.CodeInvalidCredentials, "invalid credentials", nil)
		return
	}
	if err := service.Service.User.Logout(c.Request.Context(), sessionID); err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (a *userAPI) List(c *gin.Context) {
	var req kreq.UserSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "query"})
		return
	}
	page, err := service.Service.User.List(c.Request.Context(), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, page)
}

func (a *userAPI) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid user id", map[string]string{"field": "id"})
		return
	}
	user, err := service.Service.User.Get(c.Request.Context(), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, user)
}

func (a *userAPI) Audit(c *gin.Context) {
	var req kreq.AuditRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid request", map[string]string{"field": "body"})
		return
	}
	user, err := service.Service.User.Audit(c.Request.Context(), service.OperatorID(hostreq.GetUserID(c)), req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, user)
}

func (a *userAPI) Disable(c *gin.Context) {
	a.changeStatus(c, true)
}

func (a *userAPI) Enable(c *gin.Context) {
	a.changeStatus(c, false)
}

func (a *userAPI) changeStatus(c *gin.Context, disable bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Fail(c, 400, response.CodeInvalidRequest, "invalid user id", map[string]string{"field": "id"})
		return
	}
	operator := service.OperatorID(hostreq.GetUserID(c))
	var user any
	if disable {
		user, err = service.Service.User.Disable(c.Request.Context(), operator, id)
	} else {
		user, err = service.Service.User.Enable(c.Request.Context(), operator, id)
	}
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, user)
}

func writeErr(c *gin.Context, err error) {
	var be *service.Error
	if errors.As(err, &be) {
		response.Fail(c, statusOf(be.Code), be.Code, be.Message, be.Details)
		return
	}
	response.Fail(c, 500, response.CodeInternalError, "internal error", nil)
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
