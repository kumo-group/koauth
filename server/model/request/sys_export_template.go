package request

import (
	"time"

	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/system"
)

type SysExportTemplateSearch struct {
	system.SysExportTemplate
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	common.PageInfo
}
