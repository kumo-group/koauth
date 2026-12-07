package request

import (
	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/pkg/gorm"
)

// AddMenuAuthorityInfo Add menu authority info structure
type AddMenuAuthorityInfo struct {
	Menus       []system.SysBaseMenu `json:"menus"`
	AuthorityId uint                 `json:"authorityId"` // 角色ID
}

// SetMenuAuthorities 通过菜单ID更新直接授权角色列表
type SetMenuAuthorities struct {
	MenuId           uint                          `json:"menuId" form:"menuId"`             // 菜单ID
	AuthorityIds     []uint                        `json:"authorityIds" form:"authorityIds"` // 角色ID列表
	Revisions        []AuthorityPermissionRevision `json:"revisions" form:"-"`
	ResourceRevision string                        `json:"resourceRevision" form:"-"`
}

func DefaultMenu() []system.SysBaseMenu {
	return []system.SysBaseMenu{{
		KMA_MODEL: gorm.KMA_MODEL{ID: 1},
		ParentId:  0,
		Path:      "dashboard",
		Name:      "dashboard",
		Component: "view/dashboard/index.vue",
		Sort:      1,
		Meta: system.Meta{
			Title: "仪表盘",
			Icon:  "setting",
		},
	}}
}
