package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/ai/model"
)

type CliApi struct{}

// CreateCli 创建CLI
// @Tags Cli
// @Summary 创建CLI
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.CreateSysCliRequest true "CLI基础信息"
// @Success 200 {object} common.Response{data=object,msg=string} "创建成功"
// @Router /cli/createCli [post]
func (a *CliApi) CreateCli(c *gin.Context) {
	var req model.CreateSysCliRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := cliService.CreateCli(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("创建CLI失败!")
		common.FailWithMessage("创建CLI失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "创建成功", c)
}

// GetCliList 获取CLI列表
// @Tags Cli
// @Summary 获取CLI列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.SysCliSearch true "查询条件"
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /cli/getCliList [post]
func (a *CliApi) GetCliList(c *gin.Context) {
	var req model.SysCliSearch
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := cliService.GetCliList(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取CLI列表失败!")
		common.FailWithMessage("获取CLI列表失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(common.PageResult{List: res.List, Total: res.Total, Page: res.Page, PageSize: res.PageSize}, "获取成功", c)
}

// GetCliDetail 获取CLI详情
// @Tags Cli
// @Summary 获取CLI详情
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.FindSysCliRequest true "CLI ID"
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /cli/getCliDetail [post]
func (a *CliApi) GetCliDetail(c *gin.Context) {
	var req model.FindSysCliRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := cliService.GetCliDetail(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取CLI详情失败!")
		common.FailWithMessage("获取CLI详情失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "获取成功", c)
}

// UpdateCli 更新CLI
// @Tags Cli
// @Summary 更新CLI
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.UpdateSysCliRequest true "CLI基础信息"
// @Success 200 {object} common.Response{data=object,msg=string} "更新成功"
// @Router /cli/updateCli [post]
func (a *CliApi) UpdateCli(c *gin.Context) {
	var req model.UpdateSysCliRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := cliService.UpdateCli(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("更新CLI失败!")
		common.FailWithMessage("更新CLI失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "更新成功", c)
}

// DeleteCli 删除CLI
// @Tags Cli
// @Summary 删除CLI
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.DeleteSysCliRequest true "CLI ID"
// @Success 200 {object} common.Response{msg=string} "删除成功"
// @Router /cli/deleteCli [post]
func (a *CliApi) DeleteCli(c *gin.Context) {
	var req model.DeleteSysCliRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := cliService.DeleteCli(c.Request.Context(), req); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("删除CLI失败!")
		common.FailWithMessage("删除CLI失败: "+err.Error(), c)
		return
	}
	common.OkWithMessage("删除成功", c)
}

// AddCliApis 增加CLI关联API
// @Tags Cli
// @Summary 增加CLI关联API
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.AddSysCliApisRequest true "CLI绑定API"
// @Success 200 {object} common.Response{data=object,msg=string} "保存成功"
// @Router /cli/addCliApis [post]
func (a *CliApi) AddCliApis(c *gin.Context) {
	var req model.AddSysCliApisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := cliService.AddCliApis(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("增加CLI关联API失败!")
		common.FailWithMessage("增加CLI关联API失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "保存成功", c)
}

// RemoveCliApis 减少CLI关联API
// @Tags Cli
// @Summary 减少CLI关联API
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.RemoveSysCliApisRequest true "CLI解绑API"
// @Success 200 {object} common.Response{data=object,msg=string} "移除成功"
// @Router /cli/removeCliApis [post]
func (a *CliApi) RemoveCliApis(c *gin.Context) {
	var req model.RemoveSysCliApisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := cliService.RemoveCliApis(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("减少CLI关联API失败!")
		common.FailWithMessage("减少CLI关联API失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "移除成功", c)
}

// PreviewManifest 预览CLI Manifest
// @Tags Cli
// @Summary 预览CLI Manifest
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.PreviewSysCliManifestRequest true "CLI ID"
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /cli/previewManifest [post]
func (a *CliApi) PreviewManifest(c *gin.Context) {
	var req model.PreviewSysCliManifestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := cliService.PreviewManifest(c.Request.Context(), req.CliID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("预览CLI Manifest失败!")
		common.FailWithMessage("预览CLI Manifest失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "获取成功", c)
}

// PreviewApiCommand 预览单个 API 的命令定义（用于选中即预填）
// @Tags Cli
// @Summary 预览单个API命令定义
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.PreviewApiCommandRequest true "API ID 与 CLI ID"
// @Success 200 {object} common.Response{data=object,msg=string} "获取成功"
// @Router /cli/previewApiCommand [post]
func (a *CliApi) PreviewApiCommand(c *gin.Context) {
	var req model.PreviewApiCommandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := cliService.PreviewApiCommand(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("预览API命令定义失败!")
		common.FailWithMessage("预览API命令定义失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "获取成功", c)
}

// DownloadManifest 下载CLI Manifest
// @Tags Cli
// @Summary 下载CLI Manifest
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.PreviewSysCliManifestRequest true "CLI ID"
// @Success 200 {file} file "manifest json"
// @Router /cli/downloadManifest [post]
func (a *CliApi) DownloadManifest(c *gin.Context) {
	var req model.PreviewSysCliManifestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	fileName, payload, err := cliService.DownloadManifest(c.Request.Context(), req.CliID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("下载CLI Manifest失败!")
		common.FailWithMessage("下载CLI Manifest失败: "+err.Error(), c)
		return
	}
	c.Header("Content-Type", "application/json")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fileName))
	c.Data(http.StatusOK, "application/json", payload)
}

// BuildCliBinary 编译并下载可直接运行的 CLI 二进制
// @Tags Cli
// @Summary 编译并下载CLI二进制
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/octet-stream
// @Param data body model.BuildSysCliBinaryRequest true "CLI ID 与目标平台"
// @Success 200 {file} file "cli binary"
// @Router /cli/buildCli [post]
func (a *CliApi) BuildCliBinary(c *gin.Context) {
	var req model.BuildSysCliBinaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	fileName, payload, err := cliService.BuildCliBinary(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("编译CLI二进制失败!")
		common.FailWithMessage("编译CLI二进制失败: "+err.Error(), c)
		return
	}
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fileName))
	c.Data(http.StatusOK, "application/octet-stream", payload)
}

// DownloadCliSkill 生成并下载该 CLI 的 AI 使用说明（SKILL.md + references + cli 二进制的 zip）
// @Tags Cli
// @Summary 下载CLI的AI Skill
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/zip
// @Param data body model.BuildSysCliBinaryRequest true "CLI ID 与目标平台"
// @Success 200 {file} file "skill zip"
// @Router /cli/downloadSkill [post]
func (a *CliApi) DownloadCliSkill(c *gin.Context) {
	var req model.BuildSysCliBinaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	fileName, payload, err := cliService.BuildCliSkill(c.Request.Context(), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("生成CLI Skill失败!")
		common.FailWithMessage("生成CLI Skill失败: "+err.Error(), c)
		return
	}
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fileName))
	c.Data(http.StatusOK, "application/zip", payload)
}

func (a *CliApi) FindCli(c *gin.Context) {
	var req common.GetById
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	res, err := cliService.GetCliDetail(c.Request.Context(), model.FindSysCliRequest{ID: uint(req.ID)})
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取CLI详情失败!")
		common.FailWithMessage("获取CLI详情失败: "+err.Error(), c)
		return
	}
	common.OkWithDetailed(res, "获取成功", c)
}
