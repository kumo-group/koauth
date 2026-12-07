package api

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/dashboard/model"
	dashboardSvc "github.com/kumo-group/koauth/plugin/dashboard/service"
)

type dashboardAPI struct{}

// CreateDashboard
// @Tags Dashboard
// @Summary 创建看板
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.SaveDashboard true "看板配置"
// @Success 200 {object} common.Response{data=model.Dashboard,msg=string}
// @Router /dashboard/createDashboard [post]
func (a *dashboardAPI) CreateDashboard(c *gin.Context) {
	var input model.SaveDashboard
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage("请求参数不合法", c)
		return
	}
	dashboard, err := dashboardService.Create(c.Request.Context(), input)
	if err != nil {
		fail(c, "创建看板失败", err)
		return
	}
	common.OkWithData(dashboard, c)
}

// UpdateDashboard
// @Tags Dashboard
// @Summary 更新看板
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.SaveDashboard true "看板配置"
// @Success 200 {object} common.Response{data=model.Dashboard,msg=string}
// @Router /dashboard/updateDashboard [put]
func (a *dashboardAPI) UpdateDashboard(c *gin.Context) {
	var input model.SaveDashboard
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage("请求参数不合法", c)
		return
	}
	dashboard, err := dashboardService.Update(c.Request.Context(), input)
	if err != nil {
		fail(c, "更新看板失败", err)
		return
	}
	common.OkWithData(dashboard, c)
}

// DeleteDashboard
// @Tags Dashboard
// @Summary 删除看板
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "看板 ID"
// @Success 200 {object} common.Response{msg=string}
// @Router /dashboard/deleteDashboard [delete]
func (a *dashboardAPI) DeleteDashboard(c *gin.Context) {
	id, err := parseID(c.Query("id"))
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err = dashboardService.Delete(c.Request.Context(), id); err != nil {
		fail(c, "删除看板失败", err)
		return
	}
	common.OkWithMessage("删除成功", c)
}

// GetDashboardList
// @Tags Dashboard
// @Summary 分页获取看板列表
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query model.DashboardSearch true "筛选和分页"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.Dashboard},msg=string}
// @Router /dashboard/getDashboardList [get]
func (a *dashboardAPI) GetDashboardList(c *gin.Context) {
	var input model.DashboardSearch
	if err := c.ShouldBindQuery(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	input.NormalizePagination()
	list, total, err := dashboardService.List(c.Request.Context(), input)
	if err != nil {
		fail(c, "获取看板列表失败", err)
		return
	}
	common.OkWithDetailed(common.PageResult{
		List: list, Total: total, Page: input.Page, PageSize: input.PageSize,
	}, "获取成功", c)
}

// FindDashboard
// @Tags Dashboard
// @Summary 获取看板详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "看板 ID"
// @Success 200 {object} common.Response{data=model.Dashboard,msg=string}
// @Router /dashboard/findDashboard [get]
func (a *dashboardAPI) FindDashboard(c *gin.Context) {
	id, err := parseID(c.Query("id"))
	if err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	dashboard, err := dashboardService.Get(c.Request.Context(), id)
	if err != nil {
		fail(c, "获取看板失败", err)
		return
	}
	common.OkWithData(dashboard, c)
}

// RunDashboard
// @Tags Dashboard
// @Summary 执行看板
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.RunDashboard true "执行参数"
// @Success 200 {object} common.Response{data=model.DashboardResult,msg=string}
// @Router /dashboard/runDashboard [post]
func (a *dashboardAPI) RunDashboard(c *gin.Context) {
	var input model.RunDashboard
	if err := c.ShouldBindJSON(&input); err != nil || input.DashboardID == 0 {
		common.FailWithMessage("看板 ID 不合法", c)
		return
	}
	result, err := dashboardService.RunDashboard(c.Request.Context(), input)
	if err != nil {
		fail(c, "执行看板失败", err)
		return
	}
	common.OkWithData(result, c)
}

// RunPanel
// @Tags Dashboard
// @Summary 执行单个图表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.RunPanel true "执行参数"
// @Success 200 {object} common.Response{data=model.PanelResult,msg=string}
// @Router /dashboard/runPanel [post]
func (a *dashboardAPI) RunPanel(c *gin.Context) {
	var input model.RunPanel
	if err := c.ShouldBindJSON(&input); err != nil || input.PanelID == 0 {
		common.FailWithMessage("图表 ID 不合法", c)
		return
	}
	result, err := dashboardService.RunPanel(c.Request.Context(), input)
	if err != nil {
		fail(c, "执行图表失败", err)
		return
	}
	common.OkWithData(result, c)
}

// PreviewPanel
// @Tags Dashboard
// @Summary 预览图表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.PreviewPanel true "预览参数"
// @Success 200 {object} common.Response{data=model.PanelResult,msg=string}
// @Router /dashboard/previewPanel [post]
func (a *dashboardAPI) PreviewPanel(c *gin.Context) {
	var input model.PreviewPanel
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage("请求参数不合法", c)
		return
	}
	result, err := dashboardService.PreviewPanel(c.Request.Context(), input)
	if err != nil {
		fail(c, "预览图表失败", err)
		return
	}
	common.OkWithData(result, c)
}

// GetDashboardConfig
// @Tags Dashboard
// @Summary 获取看板运行配置
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} common.Response{data=model.DashboardConfig,msg=string}
// @Router /dashboard/getDashboardConfig [get]
func (a *dashboardAPI) GetDashboardConfig(c *gin.Context) {
	value, err := configService.Get(c.Request.Context())
	if err != nil {
		fail(c, "获取看板配置失败", err)
		return
	}
	common.OkWithData(value, c)
}

// UpdateDashboardConfig
// @Tags Dashboard
// @Summary 更新看板运行配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.UpdateDashboardConfig true "看板运行配置"
// @Success 200 {object} common.Response{data=model.DashboardConfig,msg=string}
// @Router /dashboard/updateDashboardConfig [put]
func (a *dashboardAPI) UpdateDashboardConfig(c *gin.Context) {
	var input model.UpdateDashboardConfig
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage("请求参数不合法", c)
		return
	}
	value, err := configService.Update(c.Request.Context(), input)
	if err != nil {
		fail(c, "更新看板配置失败", err)
		return
	}
	common.OkWithData(value, c)
}

func parseID(value string) (uint, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("ID 不合法")
	}
	return uint(id), nil
}

func fail(c *gin.Context, message string, err error) {
	logger.WithCtx(c.Request.Context()).Mod("dashboard").Err(err).Error(message)
	switch {
	case errors.Is(err, dashboardSvc.ErrDashboardForbidden):
		common.FailWithDetailed(gin.H{"reason": "forbidden"}, "无看板访问权限", c)
	case errors.Is(err, dashboardSvc.ErrDashboardNotFound):
		common.FailWithDetailed(gin.H{"reason": "not_found"}, "看板不存在", c)
	case errors.Is(err, dashboardSvc.ErrDashboardConflict), errors.Is(err, dashboardSvc.ErrDashboardConfigConflict):
		common.FailWithDetailed(gin.H{"reason": "conflict"}, err.Error(), c)
	case errors.Is(err, dashboardSvc.ErrDashboardLimit):
		common.FailWithDetailed(gin.H{"reason": "limit"}, err.Error(), c)
	case errors.Is(err, dashboardSvc.ErrDashboardBusy):
		common.FailWithDetailed(gin.H{"reason": "busy"}, dashboardSvc.ErrDashboardBusy.Error(), c)
	default:
		var validation *dashboardSvc.ValidationError
		if errors.As(err, &validation) {
			common.FailWithDetailed(gin.H{"reason": "validation"}, validation.Error(), c)
			return
		}
		traceID := logger.FromCtx(c.Request.Context()).GetTraceID()
		if traceID == "" {
			common.FailWithMessage(message, c)
			return
		}
		common.FailWithDetailed(gin.H{"traceID": traceID, "reason": "internal"}, message+"，请联系管理员", c)
	}
}

var (
	_ = model.Dashboard{}
	_ = model.DashboardResult{}
)
