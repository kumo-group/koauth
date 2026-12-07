package initialize

import (
	"github.com/kumo-group/koauth/model/common"
)

func init() {
	_ = common.RegisterRule("PageVerify",
		common.Rules{
			"Page":     {common.NotEmpty()},
			"PageSize": {common.NotEmpty()},
		},
	)
	_ = common.RegisterRule("IdVerify",
		common.Rules{
			"Id": {common.NotEmpty()},
		},
	)
	_ = common.RegisterRule("AuthorityIdVerify",
		common.Rules{
			"AuthorityId": {common.NotEmpty()},
		},
	)
}
