package media

import (
	"io"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/media"
	sysReq "github.com/kumo-group/koauth/model/request"
)

type MediaUploadApi struct{}

// Init 初始化上传(秒传/续传探测)
// @Tags     MediaUpload
// @Summary  初始化大文件上传
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data body media.UploadInitReq true "初始化参数"
// @Success  200 {object} common.Response{data=media.UploadInitResp}
// @Router   /mediaUpload/init [post]
func (a *MediaUploadApi) Init(c *gin.Context) {
	var req media.UploadInitReq
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if max := global.KMA_CONFIG.Media.MaxFileSize; max > 0 && req.FileSize > max {
		common.FailWithMessage("文件超过大小上限", c)
		return
	}
	res, err := mediaUploadService.Init(c.Request.Context(), sysReq.GetUserID(c), req)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("init失败")
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithData(res, c)
}

// Chunk 上传一个分片
// @Tags     MediaUpload
// @Summary  上传分片
// @Security ApiKeyAuth
// @accept   multipart/form-data
// @Produce  application/json
// @Router   /mediaUpload/chunk [post]
func (a *MediaUploadApi) Chunk(c *gin.Context) {
	uploadID, _ := strconv.Atoi(c.PostForm("uploadId"))
	index, _ := strconv.Atoi(c.PostForm("chunkIndex"))
	chunkHash := c.PostForm("chunkHash")
	fh, err := c.FormFile("chunk")
	if err != nil {
		common.FailWithMessage("接收分片失败", c)
		return
	}
	f, err := fh.Open()
	if err != nil {
		common.FailWithMessage("分片读取失败", c)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		common.FailWithMessage("分片读取失败", c)
		return
	}
	if err := mediaUploadService.SaveChunk(c.Request.Context(), sysReq.GetUserID(c), uint(uploadID), index, chunkHash, data); err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("收片失败")
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithMessage("ok", c)
}

// Complete 完成合并
// @Tags     MediaUpload
// @Summary  完成上传并合并入库
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data body media.UploadCompleteReq true "完成参数"
// @Success  200 {object} common.Response{data=media.UploadCompleteResp}
// @Router   /mediaUpload/complete [post]
func (a *MediaUploadApi) Complete(c *gin.Context) {
	var req media.UploadCompleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	m, err := mediaUploadService.Complete(c.Request.Context(), sysReq.GetUserID(c), req.UploadID)
	if err != nil {
		logger.WithCtx(c.Request.Context()).Mod("biz").Err(err).Error("合并失败")
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithData(media.UploadCompleteResp{Media: m}, c)
}

// Cancel 取消上传
// @Tags     MediaUpload
// @Summary  取消上传
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    uploadId path int true "uploadId"
// @Router   /mediaUpload/{uploadId} [delete]
func (a *MediaUploadApi) Cancel(c *gin.Context) {
	uploadID, _ := strconv.Atoi(c.Param("uploadId"))
	if err := mediaUploadService.Cancel(c.Request.Context(), sysReq.GetUserID(c), uint(uploadID)); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithMessage("已取消", c)
}
