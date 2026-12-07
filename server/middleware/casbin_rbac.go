package middleware

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/model/system"
)

// CasbinHandler 拦截器
func CasbinHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		waitUse, _ := request.GetClaims(c)
		//获取请求的PATH
		path := c.Request.URL.Path
		obj := strings.TrimPrefix(path, global.KMA_CONFIG.System.RouterPrefix)
		// 获取请求方法
		act := c.Request.Method
		// 获取用户的角色
		if revision, revisionErr := system.PermissionRevision(c.Request.Context(), waitUse.AuthorityId); revisionErr == nil {
			c.Header("x-permission-version", strconv.FormatUint(revision, 10))
		}
		success, err := system.EnforcePublishedPermission(c.Request.Context(), waitUse.AuthorityId, obj, act)
		if err != nil || !success {
			details := gin.H{"permissionDenied": err == nil}
			message := "权限不足"
			if err != nil {
				message = "权限校验暂不可用"
			}
			common.FailWithDetailed(details, message, c)
			c.Abort()
			return
		}
		c.Next()
	}
}
