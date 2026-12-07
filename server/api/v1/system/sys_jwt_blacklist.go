package system

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	systemReq "github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/model/system"
)

type JwtApi struct{}

// JsonInBlacklist
// @Tags      Jwt
// @Summary   jwt加入黑名单
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Success   200  {object}  common.Response{msg=string}  "jwt加入黑名单"
// @Router    /jwt/jsonInBlacklist [post]
func (j *JwtApi) JsonInBlacklist(c *gin.Context) {
	token := systemReq.GetToken(c)
	jwt := system.JwtBlacklist{Jwt: token}
	err := jwtService.JsonInBlacklist(c.Request.Context(), jwt)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("jwt作废失败!")
		common.FailWithMessage("jwt作废失败", c)
		return
	}
	systemReq.ClearToken(c)
	common.OkWithMessage("jwt作废成功", c)
}
