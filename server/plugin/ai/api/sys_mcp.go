package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/ai/model"

	"github.com/kumo-group/koauth/core/global"
)

type McpApi struct{}

// CreateMcp 创建MCP
// @Tags McpApi
// @Summary 创建MCP
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.CreateSysMcpRequest true "MCP基础信息"
// @Success 200 {object} common.Response{data=object,msg=string} "创建成功"
// @Router /mcpApi/createMcp [post]
func (a *McpApi) CreateMcp(c *gin.Context) {
	var req model.CreateSysMcpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := mcpService.CreateMcp(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("创建MCP失败!")
		common.FailWithMessage("创建MCP失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "创建成功", c)
}

// GetMcpList 获取MCP列表
// @Tags McpApi
// @Summary 获取MCP列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.SysMcpSearch true "查询条件"
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /mcpApi/getMcpList [post]
func (a *McpApi) GetMcpList(c *gin.Context) {
	var req model.SysMcpSearch
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := mcpService.GetMcpList(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取MCP列表失败!")
		common.FailWithMessage("获取MCP列表失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(common.PageResult{List: res.List, Total: res.Total, Page: res.Page, PageSize: res.PageSize}, "获取成功", c)
}

// GetMcpDetail 获取MCP详情
// @Tags McpApi
// @Summary 获取MCP详情
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.FindSysMcpRequest true "MCP ID"
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /mcpApi/getMcpDetail [post]
func (a *McpApi) GetMcpDetail(c *gin.Context) {
	var req model.FindSysMcpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := mcpService.GetMcpDetail(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取MCP详情失败!")
		common.FailWithMessage("获取MCP详情失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "获取成功", c)
}

// UpdateMcp 更新MCP
// @Tags McpApi
// @Summary 更新MCP
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.UpdateSysMcpRequest true "MCP基础信息"
// @Success 200 {object} common.Response{data=object,msg=string} "更新成功"
// @Router /mcpApi/updateMcp [post]
func (a *McpApi) UpdateMcp(c *gin.Context) {
	var req model.UpdateSysMcpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := mcpService.UpdateMcp(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("更新MCP失败!")
		common.FailWithMessage("更新MCP失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "更新成功", c)
}

// DeleteMcp 删除MCP
// @Tags McpApi
// @Summary 删除MCP
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.DeleteSysMcpRequest true "MCP ID"
// @Success 200 {object} common.Response{msg=string} "删除成功"
// @Router /mcpApi/deleteMcp [post]
func (a *McpApi) DeleteMcp(c *gin.Context) {
	var req model.DeleteSysMcpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := mcpService.DeleteMcp(c.Request.Context(), req); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("删除MCP失败!")
		common.FailWithMessage("删除MCP失败: "+err.Error(), c)
		return
	}
	common.OkWithMessage("删除成功", c)
}

// AddMcpApis 给MCP绑定API
// @Tags McpApi
// @Summary 给MCP绑定API
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AddSysMcpApisRequest true "绑定信息"
// @Success 200 {object} common.Response{data=object,msg=string} "绑定成功"
// @Router /mcpApi/addMcpApis [post]
func (a *McpApi) AddMcpApis(c *gin.Context) {
	var req model.AddSysMcpApisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := mcpService.AddMcpApis(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("绑定API失败!")
		common.FailWithMessage("绑定API失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "绑定成功", c)
}

// RemoveMcpApis 解绑MCP的API
// @Tags McpApi
// @Summary 解绑MCP的API
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.RemoveSysMcpApisRequest true "解绑信息"
// @Success 200 {object} common.Response{data=object,msg=string} "解绑成功"
// @Router /mcpApi/removeMcpApis [post]
func (a *McpApi) RemoveMcpApis(c *gin.Context) {
	var req model.RemoveSysMcpApisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := mcpService.RemoveMcpApis(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("解绑API失败!")
		common.FailWithMessage("解绑API失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "解绑成功", c)
}

// ListMcpBindingsPublic 返回所有启用绑定的能力定义（command 列表），供 MCP 进程启动时读取。
// 此接口为公开接口（不走 JWTAuth），因为它是 MCP 动态注册的元数据源，本身是"要对外暴露的 tool 清单"。
// @Tags McpApi
// @Summary 列出MCP动态tool的能力定义
// @Produce application/json
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /mcpApi/listBindingsPublic [get]
func (a *McpApi) ListMcpBindingsPublic(c *gin.Context) {
	// 用独立的 context（公开接口可能无用户 token，但 service 层需要 ctx 做日志/DB）
	commands, err := mcpService.BuildCommandsFromBindings(c.Request.Context())
	if err != nil {
		logger.Bg().Mod("biz").Err(err).Error("获取MCP绑定能力定义失败!")
		common.FailWithMessage("获取MCP绑定能力定义失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(gin.H{"commands": commands, "server": gin.H{
		"baseUrl":    global.KMA_CONFIG.MCP.UpstreamBaseURL,
		"authHeader": global.KMA_CONFIG.MCP.AuthHeader,
	}}, "获取成功", c)
}

// PreviewMcpManifest 预览单个 MCP 的能力定义（commands 列表）
// @Tags McpApi
// @Summary 预览MCP能力定义
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body object true "mcpId"
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /mcpApi/previewManifest [post]
func (a *McpApi) PreviewMcpManifest(c *gin.Context) {
	var req struct {
		McpID uint `json:"mcpId" form:"mcpId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	commands, err := mcpService.PreviewMcpManifest(c.Request.Context(), req.McpID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("预览MCP能力定义失败!")
		common.FailWithMessage("预览MCP能力定义失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(gin.H{"commands": commands}, "获取成功", c)
}

// ListMcpPromptsPublic 返回所有 MCP 的编排 prompt 定义，供 MCP 进程启动时注册成 MCP prompt。
// 公开接口（不走 JWTAuth），AI 客户端调 prompts/list 时可见这些编排剧本。
// @Tags McpApi
// @Summary 列出MCP编排prompt
// @Produce application/json
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /mcpApi/listPromptsPublic [get]
func (a *McpApi) ListMcpPromptsPublic(c *gin.Context) {
	prompts, err := mcpService.BuildMcpPrompts(c.Request.Context())
	if err != nil {
		logger.Bg().Mod("biz").Err(err).Error("获取MCP编排prompt失败!")
		common.FailWithMessage("获取MCP编排prompt失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(gin.H{"prompts": prompts}, "获取成功", c)
}

// PreviewMcpPrompt 预览单个 MCP 的编排 prompt（markdown 内容）
// @Tags McpApi
// @Summary 预览MCP编排prompt
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body object true "mcpId"
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /mcpApi/previewPrompt [post]
func (a *McpApi) PreviewMcpPrompt(c *gin.Context) {
	var req struct {
		McpID uint `json:"mcpId" form:"mcpId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	prompt, err := mcpService.PreviewMcpPrompt(c.Request.Context(), req.McpID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("预览MCP编排prompt失败!")
		common.FailWithMessage("预览MCP编排prompt失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(prompt, "获取成功", c)
}

// PreviewApiCommand 按单个 apiId 实时生成能力定义（供"自动生成"按钮）
// @Tags McpApi
// @Summary 按API生成能力定义
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body object true "apiId"
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /mcpApi/previewApiCommand [post]
func (a *McpApi) PreviewApiCommand(c *gin.Context) {
	var req struct {
		ApiID uint `json:"apiId" form:"apiId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	cmd, err := mcpService.PreviewApiCommand(c.Request.Context(), req.ApiID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("按API生成能力定义失败!")
		common.FailWithMessage("按API生成能力定义失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(cmd, "获取成功", c)
}
