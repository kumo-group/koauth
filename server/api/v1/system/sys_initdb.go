package system

import (
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/request"

	"github.com/gin-gonic/gin"
)

type DBApi struct{}

// InitDB
// @Tags     InitDB
// @Summary  初始化用户数据库
// @Produce  application/json
// @Param    data  body      request.InitDB                  true  "初始化数据库参数"
// @Success  200   {object}  common.Response{data=string}  "初始化用户数据库"
// @Router   /init/initdb [post]
func (i *DBApi) InitDB(c *gin.Context) {
	if global.KMA_DB != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Error("已存在数据库配置!")
		common.FailWithMessage("已存在数据库配置", c)
		return
	}
	var dbInfo request.InitDB
	if err := c.ShouldBindJSON(&dbInfo); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("参数校验不通过!")
		common.FailWithMessage("参数校验不通过", c)
		return
	}
	if err := initDBService.InitDB(dbInfo); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("自动创建数据库失败!")
		common.FailWithMessage("自动创建数据库失败，请查看后台日志，检查后在进行初始化", c)
		return
	}
	common.OkWithMessage("自动创建数据库成功", c)
}

// CheckDB
// @Tags     CheckDB
// @Summary  初始化用户数据库
// @Produce  application/json
// @Success  200  {object}  common.Response{data=map[string]interface{},msg=string}  "初始化用户数据库"
// @Router   /init/checkdb [post]
func (i *DBApi) CheckDB(c *gin.Context) {
	var (
		message  = "前往初始化数据库"
		needInit = true
	)

	if global.KMA_DB != nil {
		message = "数据库无需初始化"
		needInit = false
	}
	logger.WithCtx(c.Request.Context()).Mod("biz").Info(message)
	common.OkWithDetailed(gin.H{"needInit": needInit}, message, c)
}
