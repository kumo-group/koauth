package service

import "errors"

var (
	ErrReportForbidden      = errors.New("无报表访问权限")
	ErrReportNotFound       = errors.New("报表不存在")
	ErrReportConflict       = errors.New("报表已被其他用户修改，请刷新后重试")
	ErrReportLimit          = errors.New("报表资源超过系统限制")
	ErrReportBusy           = errors.New("当前用户执行中的报表任务过多，请稍后重试")
	ErrRunNotFound          = errors.New("报表任务不存在")
	ErrReportConfigConflict = errors.New("报表配置已被其他管理员修改，请刷新后重试")
)

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

func validationError(message string) error { return &ValidationError{Message: message} }
