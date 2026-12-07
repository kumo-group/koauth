package system

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/request"
	systemRes "github.com/kumo-group/koauth/model/response"
)

type CasbinApi struct{}

// UpdateCasbin
// @Tags      Casbin
// @Summary   更新角色api权限
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      request.CasbinInReceive        true  "权限id, 权限模型列表"
// @Success   200   {object}  common.Response{msg=string}  "更新角色api权限"
// @Router    /casbin/UpdateCasbin [post]
func (cas *CasbinApi) UpdateCasbin(c *gin.Context) {
	var cmr request.CasbinInReceive
	err := c.ShouldBindJSON(&cmr)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(cmr, common.AuthorityIdVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	adminAuthorityID := request.GetUserAuthorityId(c)
	err = casbinService.UpdateCasbin(c.Request.Context(), adminAuthorityID, cmr.AuthorityId, cmr.CasbinInfos)
	if err != nil {
		permissionAPIError(c, err)
		return
	}
	common.OkWithMessage("更新成功", c)
}

// GetPolicyPathByAuthorityId
// @Tags      Casbin
// @Summary   获取权限列表
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      request.CasbinInReceive                                          true  "权限id, 权限模型列表"
// @Success   200   {object}  common.Response{data=systemRes.PolicyPathResponse,msg=string}  "获取权限列表,返回包括casbin详情列表"
// @Router    /casbin/getPolicyPathByAuthorityId [post]
func (cas *CasbinApi) GetPolicyPathByAuthorityId(c *gin.Context) {
	var casbin request.CasbinInReceive
	err := c.ShouldBindJSON(&casbin)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	err = common.Verify(casbin, common.AuthorityIdVerify)
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := authorityService.CheckAuthorityIDAuth(c.Request.Context(), request.GetUserAuthorityId(c), casbin.AuthorityId); err != nil {
		permissionAPIError(c, err)
		return
	}
	paths := casbinService.GetPolicyPathByAuthorityId(casbin.AuthorityId)
	common.OkWithDetailed(systemRes.PolicyPathResponse{Paths: paths}, "获取成功", c)
}
