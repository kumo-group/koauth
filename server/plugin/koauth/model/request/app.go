package request

import "github.com/kumo-group/koauth/model/common"

type CreateAppRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateAppRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateClientRequest struct {
	Confidential bool     `json:"confidential"`
	RedirectURIs []string `json:"redirect_uris"`
	GrantTypes   []string `json:"grant_types"`
}

type UpdateClientRequest struct {
	RedirectURIs []string `json:"redirect_uris"`
	GrantTypes   []string `json:"grant_types"`
}

type RedirectCheckRequest struct {
	RedirectURI string `json:"redirect_uri"`
	AppID       string `json:"app_id"`
}

type AppSearch struct {
	common.PageInfo
}
