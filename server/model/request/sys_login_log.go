package request

import (
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/system"
)

type SysLoginLogSearch struct {
	system.SysLoginLog
	common.PageInfo
}
