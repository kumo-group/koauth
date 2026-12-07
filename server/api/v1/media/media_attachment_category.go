package media

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/media"
)

type AttachmentCategoryApi struct{}

// GetCategoryList
// @Tags      GetCategoryList
// @Summary   媒体库分类列表
// @Security  AttachmentCategory
// @Produce   application/json
// @Success   200   {object}  common.Response{data=media.AttachmentCategory,msg=string}  "媒体库分类列表"
// @Router    /attachmentCategory/getCategoryList [get]
func (a *AttachmentCategoryApi) GetCategoryList(c *gin.Context) {
	res, err := attachmentCategoryService.GetCategoryList(c.Request.Context())
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("获取分类列表失败!")
		common.FailWithMessage("获取分类列表失败", c)
		return
	}
	common.OkWithData(res, c)
}

// AddCategory
// @Tags      AddCategory
// @Summary   添加媒体库分类
// @Security  AttachmentCategory
// @accept    application/json
// @Produce   application/json
// @Param     data  body      media.AttachmentCategory  true  "媒体库分类数据"// @Success   200   {object}  common.Response{msg=string}   "添加媒体库分类"
// @Router    /attachmentCategory/addCategory [post]
func (a *AttachmentCategoryApi) AddCategory(c *gin.Context) {
	var req media.AttachmentCategory
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("参数错误!")
		common.FailWithMessage("参数错误", c)
		return
	}

	if err := attachmentCategoryService.AddCategory(c.Request.Context(), &req); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("创建/更新失败!")
		common.FailWithMessage("创建/更新失败："+err.Error(), c)
		return
	}
	common.OkWithMessage("创建/更新成功", c)
}

// DeleteCategory
// @Tags      DeleteCategory
// @Summary   删除分类
// @Security  AttachmentCategory
// @accept    application/json
// @Produce   application/json
// @Param     data  body      common.GetById                true  "分类id"
// @Success   200   {object}  common.Response{msg=string}  "删除分类"
// @Router    /attachmentCategory/deleteCategory [post]
func (a *AttachmentCategoryApi) DeleteCategory(c *gin.Context) {
	var req common.GetById
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage("参数错误", c)
		return
	}

	if req.ID == 0 {
		common.FailWithMessage("参数错误", c)
		return
	}

	if err := attachmentCategoryService.DeleteCategory(c.Request.Context(), &req.ID); err != nil {
		common.FailWithMessage("删除失败", c)
		return
	}

	common.OkWithMessage("删除成功", c)
}
