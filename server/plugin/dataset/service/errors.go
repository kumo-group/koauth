package service

import "errors"

var (
	ErrDatasetNotFound           = errors.New("数据集不存在")
	ErrDatasetNotPublished       = errors.New("数据集尚未发布")
	ErrDatasetDisabled           = errors.New("数据集已停用")
	ErrDatasetForbidden          = errors.New("无数据集执行权限")
	ErrDatasetExportLimit        = errors.New("数据集导出超过行数限制")
	ErrSQLDatasetGlobalScopeOnly = errors.New("SQL 数据集第一阶段仅允许全数据范围角色执行")
)
