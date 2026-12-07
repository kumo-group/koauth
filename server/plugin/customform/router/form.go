package router

import (
	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/middleware"
)

type formRouter struct{}

func (r *formRouter) Init(_ *gin.RouterGroup, private *gin.RouterGroup) {
	mutations := private.Group("customForm").Use(middleware.OperationRecord())
	mutations.POST("definition", apiForm.CreateDefinition)
	mutations.PUT("definition", apiForm.UpdateDefinition)
	mutations.POST("publish", apiForm.Publish)
	mutations.POST("activateVersion", apiForm.ActivateVersion)
	mutations.PUT("archive", apiForm.ArchiveDefinition)
	mutations.POST("submissions", apiForm.CreateSubmission)

	queries := private.Group("customForm")
	queries.GET("definition", apiForm.GetDefinition)
	queries.GET("definitions", apiForm.ListDefinitions)
	queries.GET("versions", apiForm.ListVersions)
	queries.GET("runtime", apiForm.GetRuntimeForm)
	queries.GET("submissions", apiForm.ListSubmissions)
	queries.GET("submission", apiForm.GetSubmission)
	queries.GET("submissions/export", apiForm.ExportSubmissions)
}
