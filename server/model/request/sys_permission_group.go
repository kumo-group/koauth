package request

import "github.com/kumo-group/koauth/model/common"

type PermissionResources struct {
	APIIDs     []uint       `json:"apiIds"`
	MenuIDs    []uint       `json:"menuIds"`
	ButtonIDs  []uint       `json:"buttonIds"`
	LegacyAPIs []CasbinInfo `json:"legacyApis"`
}

type PermissionGroupRevision struct {
	GroupID  uint   `json:"groupId"`
	Revision uint64 `json:"revision"`
}

type AuthorityPermissionRevision struct {
	AuthorityId uint   `json:"authorityId"`
	Revision    uint64 `json:"revision"`
}

type AuthorityPermissionSave struct {
	ResourceRevision   string                    `json:"resourceRevision"`
	AuthorityId        uint                      `json:"authorityId"`
	PermissionGroupIDs []uint                    `json:"permissionGroupIds"`
	Direct             PermissionResources       `json:"direct"`
	DefaultRouter      string                    `json:"defaultRouter"`
	Revision           uint64                    `json:"revision"`
	GroupRevisions     []PermissionGroupRevision `json:"groupRevisions"`
}

type PermissionGroupSave struct {
	ResourceRevision string                        `json:"resourceRevision"`
	ID               uint                          `json:"ID"`
	Name             string                        `json:"name"`
	Code             string                        `json:"code"`
	Description      string                        `json:"description"`
	Enabled          bool                          `json:"enabled"`
	Sort             int                           `json:"sort"`
	Revision         uint64                        `json:"revision"`
	BindingRevision  uint64                        `json:"bindingRevision"`
	Resources        PermissionResources           `json:"resources"`
	RoleRevisions    []AuthorityPermissionRevision `json:"roleRevisions"`
}

type PermissionGroupSearch struct {
	common.PageInfo
	Name    string `json:"name" form:"name"`
	Code    string `json:"code" form:"code"`
	Enabled *bool  `json:"enabled" form:"enabled"`
}

type PermissionGroupVersion struct {
	ID              uint   `json:"ID"`
	Revision        uint64 `json:"revision"`
	BindingRevision uint64 `json:"bindingRevision"`
}

type PermissionGroupCopy struct {
	ID          uint   `json:"ID"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
}
