package request

import (
	"github.com/kumo-group/koauth/model/common"
)

type SysTimedTaskSearch struct {
	common.PageInfo
	Name         string `json:"name" form:"name"`
	ExecutorType string `json:"executorType" form:"executorType"`
	Enabled      *bool  `json:"enabled" form:"enabled"`
}

type SysTimedTaskLogSearch struct {
	common.PageInfo
	TaskId uint   `json:"taskId" form:"taskId"`
	Status string `json:"status" form:"status"`
}

type ToggleTimedTask struct {
	ID      uint `json:"ID" binding:"required"`
	Enabled bool `json:"enabled"`
}

type TriggerTimedTask struct {
	ID uint `json:"ID" binding:"required"`
}
