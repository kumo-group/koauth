package request

import (
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/system"
)

type SysOperationRecordSearch struct {
	system.SysOperationRecord
	common.PageInfo
}
