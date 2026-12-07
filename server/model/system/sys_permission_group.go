package system

import "github.com/kumo-group/koauth/pkg/gorm"

// SysPermissionGroup is a reusable, live-linked collection of permission resources.
type SysPermissionGroup struct {
	gorm.KMA_MODEL
	Name            string `json:"name" gorm:"size:100;not null;comment:权限组名称"`
	Code            string `json:"code" gorm:"size:100;not null;uniqueIndex;comment:权限组唯一编码"`
	Description     string `json:"description" gorm:"size:1000;comment:说明"`
	Enabled         bool   `json:"enabled" gorm:"comment:是否启用"`
	Sort            int    `json:"sort" gorm:"comment:排序"`
	Revision        uint64 `json:"revision" gorm:"not null;default:1;comment:资源版本"`
	BindingRevision uint64 `json:"bindingRevision" gorm:"not null;default:1;comment:角色引用版本"`
}

// SysPermissionMutationLock serializes metadata and permission-source writers
// across instances; its single row is acquired before reading any grant draft.
type SysPermissionMutationLock struct {
	ID uint `gorm:"primaryKey"`
}

type SysPermissionGroupAPI struct {
	PermissionGroupID uint `gorm:"primaryKey"`
	APIID             uint `gorm:"primaryKey;index"`
}

func (SysPermissionGroupAPI) TableName() string { return "sys_permission_group_apis" }

type SysPermissionGroupMenu struct {
	PermissionGroupID uint `gorm:"primaryKey"`
	MenuID            uint `gorm:"primaryKey;index"`
}

type SysPermissionGroupButton struct {
	PermissionGroupID uint `gorm:"primaryKey"`
	ButtonID          uint `gorm:"primaryKey;index"`
}

func (SysPermissionGroupButton) TableName() string { return "sys_permission_group_btns" }

type SysAuthorityPermissionGroup struct {
	AuthorityId       uint `gorm:"primaryKey"`
	PermissionGroupID uint `gorm:"primaryKey;index"`
}
