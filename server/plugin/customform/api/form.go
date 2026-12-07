package api

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/plugin/customform/model"
)

type formAPI struct{}

// CreateDefinition 创建自定义表单草稿
// @Tags CustomForm
// @Summary 创建自定义表单草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.DefinitionInput true "表单草稿"
// @Success 200 {object} common.Response{data=model.Definition,msg=string} "创建成功"
// @Router /customForm/definition [post]
func (a *formAPI) CreateDefinition(c *gin.Context) {
	var input model.DefinitionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	definition, err := serviceForm.CreateDefinition(c.Request.Context(), input)
	respond(c, definition, "创建成功", err)
}

// UpdateDefinition 保存自定义表单草稿
// @Tags CustomForm
// @Summary 保存自定义表单草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.DefinitionInput true "表单草稿"
// @Success 200 {object} common.Response{data=model.Definition,msg=string} "保存成功"
// @Router /customForm/definition [put]
func (a *formAPI) UpdateDefinition(c *gin.Context) {
	var input model.DefinitionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	definition, err := serviceForm.UpdateDefinition(c.Request.Context(), input)
	respond(c, definition, "保存成功", err)
}

// GetDefinition 获取自定义表单详情
// @Tags CustomForm
// @Summary 获取自定义表单详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param ID query integer true "表单ID"
// @Success 200 {object} common.Response{data=model.Definition,msg=string} "获取成功"
// @Router /customForm/definition [get]
func (a *formAPI) GetDefinition(c *gin.Context) {
	var input model.IDRequest
	if err := c.ShouldBindQuery(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	definition, err := serviceForm.GetDefinition(c.Request.Context(), input.ID)
	respond(c, definition, "获取成功", err)
}

// ListDefinitions 分页获取自定义表单
// @Tags CustomForm
// @Summary 分页获取自定义表单
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query model.DefinitionSearch true "查询条件"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.DefinitionSummary},msg=string} "获取成功"
// @Router /customForm/definitions [get]
func (a *formAPI) ListDefinitions(c *gin.Context) {
	var input model.DefinitionSearch
	if err := c.ShouldBindQuery(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceForm.ListDefinitions(c.Request.Context(), input)
	if err != nil {
		fail(c, err)
		return
	}
	common.OkWithDetailed(common.PageResult{List: list, Total: total, Page: input.Page, PageSize: input.PageSize}, "获取成功", c)
}

// Publish 发布一个不可变表单版本
// @Tags CustomForm
// @Summary 发布自定义表单
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.RevisionRequest true "发布请求"
// @Success 200 {object} common.Response{data=model.Version,msg=string} "发布成功"
// @Router /customForm/publish [post]
func (a *formAPI) Publish(c *gin.Context) {
	var input model.RevisionRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	version, err := serviceForm.Publish(c.Request.Context(), input)
	respond(c, version, "发布成功", err)
}

// ListVersions 获取表单发布版本
// @Tags CustomForm
// @Summary 获取表单发布版本
// @Security ApiKeyAuth
// @Produce application/json
// @Param ID query integer true "表单ID"
// @Success 200 {object} common.Response{data=[]model.Version,msg=string} "获取成功"
// @Router /customForm/versions [get]
func (a *formAPI) ListVersions(c *gin.Context) {
	var input model.IDRequest
	if err := c.ShouldBindQuery(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	versions, err := serviceForm.ListVersions(c.Request.Context(), input.ID)
	respond(c, versions, "获取成功", err)
}

// ActivateVersion 激活历史发布版本
// @Tags CustomForm
// @Summary 激活历史发布版本
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.ActivateVersionRequest true "版本请求"
// @Success 200 {object} common.Response{data=model.Definition,msg=string} "切换成功"
// @Router /customForm/activateVersion [post]
func (a *formAPI) ActivateVersion(c *gin.Context) {
	var input model.ActivateVersionRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	definition, err := serviceForm.ActivateVersion(c.Request.Context(), input)
	respond(c, definition, "切换成功", err)
}

// ArchiveDefinition 归档自定义表单
// @Tags CustomForm
// @Summary 归档自定义表单
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.RevisionRequest true "归档请求"
// @Success 200 {object} common.Response{msg=string} "归档成功"
// @Router /customForm/archive [put]
func (a *formAPI) ArchiveDefinition(c *gin.Context) {
	var input model.RevisionRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceForm.Archive(c.Request.Context(), input); err != nil {
		fail(c, err)
		return
	}
	common.OkWithMessage("归档成功", c)
}

// GetRuntimeForm 获取当前或指定发布版本表单
// @Tags CustomForm
// @Summary 获取当前或指定发布版本表单
// @Security ApiKeyAuth
// @Produce application/json
// @Param ID query integer true "表单ID"
// @Param versionID query integer false "指定发布版本ID"
// @Success 200 {object} common.Response{data=model.RuntimeForm,msg=string} "获取成功"
// @Router /customForm/runtime [get]
func (a *formAPI) GetRuntimeForm(c *gin.Context) {
	var input model.RuntimeRequest
	if err := c.ShouldBindQuery(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	runtime, err := serviceForm.GetRuntimeForm(c.Request.Context(), input.ID, input.VersionID)
	respond(c, runtime, "获取成功", err)
}

// CreateSubmission 提交表单
// @Tags CustomFormSubmission
// @Summary 提交表单
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body model.SubmissionInput true "提交内容"
// @Success 200 {object} common.Response{data=model.Submission,msg=string} "提交成功"
// @Router /customForm/submissions [post]
func (a *formAPI) CreateSubmission(c *gin.Context) {
	var input model.SubmissionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	submission, err := serviceForm.CreateSubmission(c.Request.Context(), input)
	respond(c, submission, "提交成功", err)
}

// ListSubmissions 分页获取表单提交记录
// @Tags CustomFormSubmission
// @Summary 分页获取表单提交记录
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query model.SubmissionSearch true "查询条件"
// @Success 200 {object} common.Response{data=common.PageResult{list=[]model.Submission},msg=string} "获取成功"
// @Router /customForm/submissions [get]
func (a *formAPI) ListSubmissions(c *gin.Context) {
	var input model.SubmissionSearch
	if err := c.ShouldBindQuery(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceForm.ListSubmissions(c.Request.Context(), input)
	if err != nil {
		fail(c, err)
		return
	}
	common.OkWithDetailed(common.PageResult{List: list, Total: total, Page: input.Page, PageSize: input.PageSize}, "获取成功", c)
}

// GetSubmission 获取提交详情
// @Tags CustomFormSubmission
// @Summary 获取提交详情
// @Security ApiKeyAuth
// @Produce application/json
// @Param ID query integer true "提交ID"
// @Param formID query integer true "表单ID"
// @Success 200 {object} common.Response{data=model.Submission,msg=string} "获取成功"
// @Router /customForm/submission [get]
func (a *formAPI) GetSubmission(c *gin.Context) {
	var input model.SubmissionIDRequest
	if err := c.ShouldBindQuery(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	submission, err := serviceForm.GetSubmission(c.Request.Context(), input.FormID, input.ID)
	respond(c, submission, "获取成功", err)
}

// ExportSubmissions 导出表单提交记录
// @Tags CustomFormSubmission
// @Summary 导出表单提交记录CSV
// @Security ApiKeyAuth
// @Produce text/csv
// @Param ID query integer true "表单ID"
// @Success 200 {file} binary "CSV文件"
// @Router /customForm/submissions/export [get]
func (a *formAPI) ExportSubmissions(c *gin.Context) {
	var input model.IDRequest
	if err := c.ShouldBindQuery(&input); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	filename, content, err := serviceForm.ExportSubmissions(c.Request.Context(), input.ID)
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	c.Data(http.StatusOK, "text/csv; charset=utf-8", content)
}

func respond(c *gin.Context, data any, message string, err error) {
	if err != nil {
		fail(c, err)
		return
	}
	common.OkWithDetailed(data, message, c)
}

func fail(c *gin.Context, err error) {
	logger.WithCtx(c.Request.Context()).Mod("custom-form").Err(err).Error("自定义表单请求失败")
	common.FailWithMessage(err.Error(), c)
}

var (
	_ model.Definition
	_ model.RuntimeForm
)
