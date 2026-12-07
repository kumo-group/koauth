package response

import (
	"github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/model/system"
)

type PermissionCounts struct {
	APIs    int `json:"apis"`
	Menus   int `json:"menus"`
	Buttons int `json:"buttons"`
}

type PermissionGroupDetail struct {
	system.SysPermissionGroup
	Resources      request.PermissionResources `json:"resources"`
	Counts         PermissionCounts            `json:"counts"`
	AuthorityCount int64                       `json:"authorityCount"`
}

type PermissionSource struct {
	Type    string `json:"type"`
	GroupID uint   `json:"groupId,omitempty"`
	Name    string `json:"name"`
	Reason  string `json:"reason,omitempty"`
}

type EffectivePermissions struct {
	APIIDs    []uint               `json:"apiIds"`
	APIs      []request.CasbinInfo `json:"apis"`
	MenuIDs   []uint               `json:"menuIds"`
	ButtonIDs []uint               `json:"buttonIds"`
}

type AuthorityPermissionConfig struct {
	ResourceRevision   string                            `json:"resourceRevision"`
	AuthorityId        uint                              `json:"authorityId"`
	Direct             request.PermissionResources       `json:"direct"`
	PermissionGroupIDs []uint                            `json:"permissionGroupIds"`
	PermissionGroups   []PermissionGroupDetail           `json:"permissionGroups"`
	Effective          EffectivePermissions              `json:"effective"`
	Sources            map[string][]PermissionSource     `json:"sources"`
	Revision           uint64                            `json:"revision"`
	GroupRevisions     []request.PermissionGroupRevision `json:"groupRevisions"`
	DefaultRouter      string                            `json:"defaultRouter"`
	DefaultRouterValid bool                              `json:"defaultRouterValid"`
	Warnings           []string                          `json:"warnings"`
}

type AuthorityPermissionImpact struct {
	AuthorityId        uint                        `json:"authorityId"`
	AuthorityName      string                      `json:"authorityName"`
	Revision           uint64                      `json:"revision"`
	Added              request.PermissionResources `json:"added"`
	Removed            request.PermissionResources `json:"removed"`
	DefaultRouterValid bool                        `json:"defaultRouterValid"`
	Warnings           []string                    `json:"warnings"`
}

type PermissionGroupPreview struct {
	ResourceRevision string                      `json:"resourceRevision"`
	Group            PermissionGroupDetail       `json:"group"`
	Roles            []AuthorityPermissionImpact `json:"roles"`
	Revision         uint64                      `json:"revision"`
	BindingRevision  uint64                      `json:"bindingRevision"`
}

type PermissionRoleReference struct {
	AuthorityId   uint   `json:"authorityId"`
	AuthorityName string `json:"authorityName"`
}

type PermissionCatalog struct {
	ResourceRevision string               `json:"resourceRevision"`
	APIs             []system.SysApi      `json:"apis"`
	Menus            []system.SysBaseMenu `json:"menus"`
}

type PermissionResourceRoles struct {
	ResourceRevision      string                                `json:"resourceRevision"`
	AuthorityIDs          []uint                                `json:"authorityIds"`
	DirectAuthorityIDs    []uint                                `json:"directAuthorityIds"`
	EffectiveAuthorityIDs []uint                                `json:"effectiveAuthorityIds"`
	Sources               map[string][]PermissionSource         `json:"sources"`
	Revisions             []request.AuthorityPermissionRevision `json:"revisions"`
}
