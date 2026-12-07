package media

type UploadInitResp struct {
	Instant        bool                   `json:"instant"`
	UploadID       uint                   `json:"uploadId"`
	UploadedChunks []int                  `json:"uploadedChunks"`
	Media          *FileUploadAndDownload `json:"media,omitempty"`
}

type UploadCompleteResp struct {
	Media FileUploadAndDownload `json:"media"`
}
