package system

import "github.com/kumo-group/koauth/pkg/gorm"

type SysBaseMenuBtn struct {
	gorm.KMA_MODEL
	Name          string `json:"name" gorm:"comment:按钮关键key"`
	Desc          string `json:"desc" gorm:"按钮备注"`
	SysBaseMenuID uint   `json:"sysBaseMenuID" gorm:"comment:菜单ID"`
}
