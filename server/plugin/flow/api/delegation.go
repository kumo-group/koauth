package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/flow/model"
)

type DelegationApi struct{}

// GetList
// @Tags FlowDelegation
// @Summary 获取我的委托规则
// @Security ApiKeyAuth
// @Success 200 {object} common.Response{data=[]model.FlowDelegation,msg=string}
// @Router /flow/delegation/getList [get]
func (a *DelegationApi) GetList(c *gin.Context) {
	var result []model.FlowDelegation
	result, err := delegationService.ListMine(c.Request.Context())
	respondResult(c, result, err, "获取成功")
}

// GetFlowOptions
// @Tags FlowDelegation
// @Summary 获取可用于委托范围的流程选项
// @Security ApiKeyAuth
// @Success 200 {object} common.Response{data=[]model.FlowOption,msg=string}
// @Router /flow/delegation/getFlowOptions [get]
func (a *DelegationApi) GetFlowOptions(c *gin.Context) {
	var result []model.FlowOption
	result, err := delegationService.ListFlowOptions(c.Request.Context())
	respondResult(c, result, err, "获取成功")
}

// Create
// @Tags FlowDelegation
// @Summary 创建委托规则
// @Security ApiKeyAuth
// @Param data body model.DelegationCreate true "委托规则"
// @Success 200 {object} common.Response{data=model.FlowDelegation,msg=string}
// @Router /flow/delegation/create [post]
func (a *DelegationApi) Create(c *gin.Context) {
	var req model.DelegationCreate
	if !bindJSON(c, &req) {
		return
	}
	result, err := delegationService.Create(c.Request.Context(), req.Model())
	respondResult(c, result, err, "创建成功")
}

// Update
// @Tags FlowDelegation
// @Summary 更新委托规则
// @Security ApiKeyAuth
// @Param data body model.DelegationUpdate true "委托规则"
// @Success 200 {object} common.Response{data=model.FlowDelegation,msg=string}
// @Router /flow/delegation/update [put]
func (a *DelegationApi) Update(c *gin.Context) {
	var req model.DelegationUpdate
	if !bindJSON(c, &req) {
		return
	}
	result, err := delegationService.Update(c.Request.Context(), req.Model())
	respondResult(c, result, err, "更新成功")
}

// Delete
// @Tags FlowDelegation
// @Summary 删除委托规则
// @Security ApiKeyAuth
// @Param ID query int true "规则 ID"
// @Success 200 {object} common.Response{msg=string}
// @Router /flow/delegation/delete [delete]
func (a *DelegationApi) Delete(c *gin.Context) {
	var req model.DelegationID
	if err := c.ShouldBindQuery(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := delegationService.Delete(c.Request.Context(), req.ID); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithMessage("删除成功", c)
}
