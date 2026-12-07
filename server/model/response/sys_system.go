package response

import "github.com/kumo-group/koauth/core/config"

type SysConfigResponse struct {
	Config config.Server `json:"config"`
}
