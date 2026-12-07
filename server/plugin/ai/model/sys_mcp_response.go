package model

import (
	sysModel "github.com/kumo-group/koauth/model/system"
)

type SysMcpListItem struct {
	SysMcp
	ApiCount int64 `json:"apiCount"`
}

type SysMcpListResponse struct {
	List     []SysMcpListItem `json:"list"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
}

type SysMcpBoundApi struct {
	SysMcpApi
	Api sysModel.SysApi `json:"api"`
}

type SysMcpDetailResponse struct {
	Mcp      SysMcp           `json:"mcp"`
	Bindings []SysMcpBoundApi `json:"bindings"`
}
