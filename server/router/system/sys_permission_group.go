package system

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/middleware"
)

type PermissionGroupRouter struct{}

func (r *PermissionGroupRouter) InitPermissionGroupRouter(router *gin.RouterGroup) {
	read := router.Group("permissionGroup")
	read.POST("list", permissionGroupApi.List)
	read.POST("get", permissionGroupApi.Get)
	read.POST("preview", permissionGroupApi.Preview)
	read.POST("references", permissionGroupApi.References)
	write := router.Group("permissionGroup").Use(middleware.OperationRecord())
	write.POST("create", permissionGroupApi.Create)
	write.PUT("update", permissionGroupApi.Update)
	write.POST("copy", permissionGroupApi.Copy)
	write.DELETE("delete", permissionGroupApi.Delete)
}

type AuthorityPermissionRouter struct{}

func (r *AuthorityPermissionRouter) InitAuthorityPermissionRouter(router *gin.RouterGroup) {
	read := router.Group("authorityPermission")
	read.POST("catalog", authorityPermissionApi.Catalog)
	read.POST("get", authorityPermissionApi.Get)
	read.POST("preview", authorityPermissionApi.Preview)
	write := router.Group("authorityPermission").Use(middleware.OperationRecord())
	write.PUT("save", authorityPermissionApi.Save)
}
