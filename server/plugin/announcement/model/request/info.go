package request

import (
	"time"

	"github.com/kumo-group/koauth/model/common"
)

type InfoSearch struct {
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	common.PageInfo
}
