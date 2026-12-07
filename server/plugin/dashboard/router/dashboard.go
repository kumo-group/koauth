package router

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/middleware"
)

type dashboardRouter struct{}

func (r *dashboardRouter) Init(_ *gin.RouterGroup, private *gin.RouterGroup) {
	write := private.Group("dashboard").Use(middleware.OperationRecord())
	write.POST("createDashboard", dashboardAPI.CreateDashboard)
	write.PUT("updateDashboard", dashboardAPI.UpdateDashboard)
	write.DELETE("deleteDashboard", dashboardAPI.DeleteDashboard)
	write.PUT("updateDashboardConfig", dashboardAPI.UpdateDashboardConfig)

	read := private.Group("dashboard")
	read.GET("getDashboardList", dashboardAPI.GetDashboardList)
	read.GET("findDashboard", dashboardAPI.FindDashboard)
	read.POST("runDashboard", dashboardAPI.RunDashboard)
	read.POST("runPanel", dashboardAPI.RunPanel)
	read.POST("previewPanel", dashboardAPI.PreviewPanel)
	read.GET("getDashboardConfig", dashboardAPI.GetDashboardConfig)
}
