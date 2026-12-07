package system

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/system"
)

type SecurityConfigApi struct{}

// GetSecurityConfig
// @Tags      SecurityConfig
// @Summary   获取安全配置
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Success   200  {object}  common.Response{data=system.SysSecurityConfig,msg=string}  "获取安全配置"
// @Router    /securityConfig/getSecurityConfig [get]
func (s *SecurityConfigApi) GetSecurityConfig(c *gin.Context) {
	cfg, err := securityConfigService.Get(c.Request.Context())
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取安全配置失败!")
		common.FailWithMessage("获取安全配置失败", c)
		return
	}
	common.OkWithDetailed(cfg, "获取成功", c)
}

// SetSecurityConfig
// @Tags      SecurityConfig
// @Summary   设置安全配置
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      system.SysSecurityConfig                                     true  "安全配置"
// @Success   200   {object}  common.Response{data=system.SysSecurityConfig,msg=string}  "设置安全配置"
// @Router    /securityConfig/setSecurityConfig [post]
func (s *SecurityConfigApi) SetSecurityConfig(c *gin.Context) {
	var cfg system.SysSecurityConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := securityConfigService.Set(c.Request.Context(), cfg); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("设置安全配置失败!")
		common.FailWithMessage("设置安全配置失败", c)
		return
	}
	saved := securityConfigService.Current(c.Request.Context())
	common.OkWithDetailed(saved, "设置成功", c)
}
