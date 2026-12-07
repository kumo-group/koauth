package request

import (
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/system"
)

type SysApiTokenSearch struct {
	system.SysApiToken
	common.PageInfo
	Status *bool `json:"status" form:"status"`
}
