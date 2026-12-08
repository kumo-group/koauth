package request

import "github.com/kumo-group/koauth/model/common"

type EmailRequest struct {
	Email string `json:"email"`
}

type RegisterRequest struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ResetPasswordRequest struct {
	Email    string `json:"email"`
	Code     string `json:"code"`
	Password string `json:"password"`
}

type UpdateProfileRequest struct {
	DisplayName string `json:"display_name"`
	AvatarURL   string `json:"avatar_url"`
	Phone       string `json:"phone"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

type AuditRequest struct {
	UserID string `json:"user_id"`
	Action string `json:"action"`
	Remark string `json:"remark"`
}

type UserSearch struct {
	common.PageInfo
}
