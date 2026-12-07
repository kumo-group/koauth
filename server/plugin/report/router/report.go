package router

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/middleware"
)

type reportRouter struct{}

func (r *reportRouter) Init(_ *gin.RouterGroup, private *gin.RouterGroup) {
	write := private.Group("report").Use(middleware.OperationRecord())
	write.POST("createReport", reportAPI.CreateReport)
	write.PUT("updateReport", reportAPI.UpdateReport)
	write.DELETE("deleteReport", reportAPI.DeleteReport)
	write.POST("publishReport", reportAPI.PublishReport)
	write.PUT("setReportEnabled", reportAPI.SetReportEnabled)
	write.POST("rollbackReport", reportAPI.RollbackReport)
	write.POST("createExport", reportAPI.CreateExport)
	write.POST("cancelRun", reportAPI.CancelRun)
	write.POST("saveSchedule", reportAPI.SaveSchedule)
	write.DELETE("deleteSchedule", reportAPI.DeleteSchedule)
	write.POST("copyReport", reportAPI.CopyReport)
	write.PUT("updateReportConfig", reportAPI.UpdateReportConfig)

	read := private.Group("report")
	read.GET("getReportList", reportAPI.GetReportList)
	read.GET("findReport", reportAPI.FindReport)
	read.POST("previewReport", reportAPI.PreviewReport)
	read.GET("getRunList", reportAPI.GetRunList)
	read.GET("findRun", reportAPI.FindRun)
	read.GET("downloadArtifact", reportAPI.DownloadArtifact)
	read.GET("getScheduleList", reportAPI.GetScheduleList)
	read.GET("getRevisionList", reportAPI.GetRevisionList)
	read.GET("getReportConfig", reportAPI.GetReportConfig)
}
