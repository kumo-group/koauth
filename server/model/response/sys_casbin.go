package response

import (
	"github.com/kumo-group/koauth/model/request"
)

type PolicyPathResponse struct {
	Paths []request.CasbinInfo `json:"paths"`
}
