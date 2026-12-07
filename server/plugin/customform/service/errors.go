package service

import "errors"

var (
	ErrDefinitionNotFound = errors.New("表单不存在或无权访问")
	ErrVersionNotFound    = errors.New("表单版本不存在或无权访问")
	ErrSubmissionNotFound = errors.New("提交记录不存在或无权访问")
	ErrRevisionConflict   = errors.New("表单已被其他操作更新，请刷新后重试")
	ErrArchived           = errors.New("已归档表单不能继续修改或提交")
	ErrNotPublished       = errors.New("表单尚未发布")
	ErrVersionOutdated    = errors.New("表单已发布新版本，请刷新后重新填写")
)
