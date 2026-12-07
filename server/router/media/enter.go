package media

import (
	api "github.com/kumo-group/koauth/api/v1"
)

type RouterGroup struct {
	AttachmentCategoryRouter
	FileUploadAndDownloadRouter
	MediaUploadRouter
}

var (
	attachmentCategoryApi    = api.ApiGroupApp.MediaApiGroup.AttachmentCategoryApi
	fileUploadAndDownloadApi = api.ApiGroupApp.MediaApiGroup.FileUploadAndDownloadApi
	mediaUploadApi           = api.ApiGroupApp.MediaApiGroup.MediaUploadApi
)
