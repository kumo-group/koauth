package response

type PermissionMenuRoles struct {
	PermissionResourceRoles
	DefaultRouterAuthorityIDs []uint `json:"defaultRouterAuthorityIds"`
}
