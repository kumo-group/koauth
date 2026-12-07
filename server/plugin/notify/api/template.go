package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/plugin/notify/model"
)

type templateAPI struct{}

// Create 创建模板
// @Tags Notify
// @Summary 创建消息模板
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.TemplateInput true "模板内容"
// @Success 200 {object} common.Response{data=model.Template,msg=string} "创建成功"
// @Router /notify/template [post]
func (a *templateAPI) Create(c *gin.Context) {
	var input model.TemplateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	record, err := serviceTemplate.Create(c.Request.Context(), input)
	respond(c, record, "创建成功", err)
}

// Update 更新模板
// @Tags Notify
// @Summary 更新消息模板
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.TemplateInput true "模板内容"
// @Success 200 {object} common.Response{data=model.Template,msg=string} "保存成功"
// @Router /notify/template [put]
func (a *templateAPI) Update(c *gin.Context) {
	var input model.TemplateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	record, err := serviceTemplate.Update(c.Request.Context(), input)
	respond(c, record, "保存成功", err)
}

// Delete 删除模板
// @Tags Notify
// @Summary 删除消息模板
// @Security ApiKeyAuth
// @Produce application/json
// @Param ID query integer true "模板ID"
// @Success 200 {object} common.Response{msg=string} "删除成功"
// @Router /notify/template [delete]
func (a *templateAPI) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("ID"), 10, 64)
	if err != nil {
		common.FailWithMessage("模板ID非法", c)
		return
	}
	respond(c, nil, "删除成功", serviceTemplate.Delete(c.Request.Context(), uint(id)))
}

// Get 模板详情
// @Tags Notify
// @Summary 获取消息模板详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param ID query integer true "模板ID"
// @Success 200 {object} common.Response{data=model.Template,msg=string} "获取成功"
// @Router /notify/template [get]
func (a *templateAPI) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("ID"), 10, 64)
	if err != nil {
		common.FailWithMessage("模板ID非法", c)
		return
	}
	record, err := serviceTemplate.Get(c.Request.Context(), uint(id))
	respond(c, record, "获取成功", err)
}

// List 模板列表
// @Tags Notify
// @Summary 分页获取消息模板列表
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query model.TemplateSearch true "模板查询条件"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.Template},msg=string} "获取成功"
// @Router /notify/templates [get]
func (a *templateAPI) List(c *gin.Context) {
	var search model.TemplateSearch
	if err := c.ShouldBindQuery(&search); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceTemplate.List(c.Request.Context(), search)
	if err != nil {
		fail(c, err)
		return
	}
	common.OkWithDetailed(common.PageResult{
		List: list, Total: total, Page: search.Page, PageSize: search.PageSize,
	}, "获取成功", c)
}

// Preview 模板渲染预览
// @Tags Notify
// @Summary 预览消息模板渲染结果
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.TemplatePreview true "预览请求"
// @Success 200 {object} common.Response{data=model.RenderedPreview,msg=string} "预览成功"
// @Router /notify/template/preview [post]
func (a *templateAPI) Preview(c *gin.Context) {
	var input model.TemplatePreview
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	preview, err := serviceTemplate.Preview(c.Request.Context(), input)
	respond(c, preview, "预览成功", err)
}

// TestForm 获取模板测试动态表单
// @Tags Notify
// @Summary 获取消息模板测试动态表单
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query model.TemplateTestFormQuery true "模板与通道"
// @Success 200 {object} common.Response{data=model.TemplateTestForm,msg=string} "获取成功"
// @Router /notify/template/test-form [get]
func (a *templateAPI) TestForm(c *gin.Context) {
	var query model.TemplateTestFormQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	form, err := serviceTemplate.TestForm(c.Request.Context(), query.ID, query.ChannelCode)
	respond(c, form, "获取成功", err)
}

// Test 发送一条模板测试消息
// @Tags Notify
// @Summary 发送消息模板测试消息
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.TemplateTest true "测试消息"
// @Success 200 {object} common.Response{data=model.SendResult,msg=string} "测试消息已提交"
// @Router /notify/template/test [post]
func (a *templateAPI) Test(c *gin.Context) {
	var input model.TemplateTest
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	result, err := serviceTemplate.Test(c.Request.Context(), input, request.GetUserID(c))
	respond(c, result, "测试消息已提交", err)
}

// GetMeta 返回分类、通道与厂商枚举，前端下拉直接消费，避免各端硬编码
// @Tags Notify
// @Summary 获取通知中心枚举元数据
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} common.Response{data=object{categories=[]string,channels=[]string,webhookProviders=[]string,smsProviders=[]string},msg=string} "获取成功"
// @Router /notify/meta [get]
func (a *templateAPI) GetMeta(c *gin.Context) {
	common.OkWithDetailed(gin.H{
		"categories":       model.Categories(),
		"channels":         model.Channels(),
		"webhookProviders": model.WebhookProviders(),
		"smsProviders":     model.SMSProviders(),
	}, "获取成功", c)
}

var (
	_ model.Template
	_ model.RenderedPreview
	_ model.TemplateTestForm
	_ model.SendResult
)
