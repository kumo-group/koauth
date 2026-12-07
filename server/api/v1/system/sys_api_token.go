package system

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	sysReq "github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/model/system"
)

type ApiTokenApi struct{}

// CreateApiToken 签发Token
// @Tags      SysApiToken
// @Summary   签发ApiToken
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      object                                       true  "用户ID, 角色ID, 有效天数(-1为永久), 备注"
// @Success   200   {object}  common.Response{data=object,msg=string}    "签发ApiToken"
// @Router    /sysApiToken/createApiToken [post]
func (s *ApiTokenApi) CreateApiToken(c *gin.Context) {
	var req struct {
		UserID      uint   `json:"userId"`
		AuthorityID uint   `json:"authorityId"`
		Days        int    `json:"days"` // -1为永久, 其他为天数
		Remark      string `json:"remark"`
	}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}

	token := system.SysApiToken{
		UserID:      req.UserID,
		AuthorityID: req.AuthorityID,
		Remark:      req.Remark,
	}

	jwtStr, err := apiTokenService.CreateApiToken(c.Request.Context(), token, req.Days)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("签发失败!")
		common.FailWithMessage("签发失败: "+err.Error(), c)
		return
	}

	common.OkWithDetailed(gin.H{"token": jwtStr}, "签发成功", c)
}

// GetApiTokenList 获取列表
// @Tags      SysApiToken
// @Summary   分页获取ApiToken列表
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      sysReq.SysApiTokenSearch                            true  "页码, 每页大小, 搜索条件"
// @Success   200   {object}  common.Response{data=common.PageResult,msg=string}  "分页获取ApiToken列表,返回包括列表,总数,页码,每页数量"
// @Router    /sysApiToken/getApiTokenList [post]
func (s *ApiTokenApi) GetApiTokenList(c *gin.Context) {
	var pageInfo sysReq.SysApiTokenSearch
	err := c.ShouldBindJSON(&pageInfo)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := apiTokenService.GetApiTokenList(c.Request.Context(), pageInfo)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取失败!")
		common.FailWithMessage("获取失败", c)
		return
	}
	common.OkWithDetailed(common.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

// DeleteApiToken 作废Token
// @Tags      SysApiToken
// @Summary   作废ApiToken
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      system.SysApiToken             true  "ApiToken的ID"
// @Success   200   {object}  common.Response{msg=string}  "作废ApiToken"
// @Router    /sysApiToken/deleteApiToken [post]
func (s *ApiTokenApi) DeleteApiToken(c *gin.Context) {
	var req system.SysApiToken
	err := c.ShouldBindJSON(&req)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = apiTokenService.DeleteApiToken(c.Request.Context(), req.ID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("作废失败!")
		common.FailWithMessage("作废失败", c)
		return
	}
	common.OkWithMessage("作废成功", c)
}
