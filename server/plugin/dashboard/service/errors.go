package service

import "errors"

var (
	ErrDashboardForbidden      = errors.New("无看板访问权限")
	ErrDashboardNotFound       = errors.New("看板不存在")
	ErrDashboardConflict       = errors.New("看板已被其他用户修改，请刷新后重试")
	ErrDashboardLimit          = errors.New("看板资源数量超过系统限制")
	ErrDashboardBusy           = errors.New("当前用户执行中的看板过多，请稍后重试")
	ErrDashboardConfigConflict = errors.New("看板配置已被其他管理员修改，请刷新后重试")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func validationError(message string) error { return &ValidationError{Message: message} }
