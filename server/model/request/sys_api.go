package request

import (
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/system"
)

// api分页条件查询及排序结构体
type SearchApiParams struct {
	system.SysApi
	common.PageInfo
	OrderKey string `json:"orderKey"` // 排序
	Desc     bool   `json:"desc"`     // 排序方式:升序false(默认)|降序true
}

// SetApiAuthorities 通过API路径和方法更新直接授权角色列表
type SetApiAuthorities struct {
	Path             string                        `json:"path" form:"path"`                 // API路径
	Method           string                        `json:"method" form:"method"`             // 请求方法
	AuthorityIds     []uint                        `json:"authorityIds" form:"authorityIds"` // 角色ID列表
	Revisions        []AuthorityPermissionRevision `json:"revisions" form:"-"`
	ResourceRevision string                        `json:"resourceRevision" form:"-"`
}
