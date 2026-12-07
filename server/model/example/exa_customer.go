package example

import (
	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/pkg/gorm"
)

type ExaCustomer struct {
	gorm.KMA_MODEL
	CustomerName       string         `json:"customerName" form:"customerName" gorm:"comment:客户名"`                   // 客户名
	CustomerPhoneData  string         `json:"customerPhoneData" form:"customerPhoneData" gorm:"comment:客户手机号"`       // 客户手机号
	SysUserID          uint           `json:"sysUserId" form:"sysUserId" gorm:"comment:管理ID"`                        // 管理ID
	SysUserAuthorityID uint           `json:"sysUserAuthorityID" form:"sysUserAuthorityID" gorm:"comment:管理角色ID"`    // 管理角色ID
	DeptId             uint           `json:"deptId" form:"deptId" gorm:"column:dept_id;comment:归属部门ID(数据权限)"`       // 归属部门(数据权限引擎自动盖章/过滤)
	CreatedBy          uint           `json:"createdBy" form:"createdBy" gorm:"column:created_by;comment:创建人(数据权限)"` // 创建人(数据权限引擎自动盖章/过滤)
	SysUser            system.SysUser `json:"sysUser" form:"sysUser" gorm:"comment:管理详情"`                            // 管理详情
}
