package api

var Api = new(apiGroup)

type apiGroup struct {
	Health healthAPI
	User   userAPI
	App        appAPI
	Permission permissionAPI
	Grant      grantAPI
	OAuth      oauthAPI
}
