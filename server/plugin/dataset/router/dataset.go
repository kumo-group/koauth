package router

import "github.com/gin-gonic/gin"

type datasetRouter struct{}

func (r *datasetRouter) Init(_ *gin.RouterGroup, private *gin.RouterGroup) {
	group := private.Group("dataset")
	{
		group.POST("createDataset", datasetAPI.CreateDataset)
		group.PUT("updateDataset", datasetAPI.UpdateDataset)
		group.DELETE("deleteDataset", datasetAPI.DeleteDataset)
		group.POST("publishDataset", datasetAPI.PublishDataset)
		group.PUT("updateDatasetFields", datasetAPI.UpdateFields)
		group.PUT("updateDatasetParameters", datasetAPI.UpdateParameters)
		group.PUT("updateDatasetGrants", datasetAPI.UpdateGrants)
	}
	{
		group.GET("getDatasetList", datasetAPI.GetDatasetList)
		group.GET("findDataset", datasetAPI.FindDataset)
		group.POST("testDataset", datasetAPI.TestDataset)
		group.GET("describeDataset", datasetAPI.DescribeDataset)
		group.POST("executeDataset", datasetAPI.ExecuteDataset)
		group.GET("getTables", datasetAPI.GetTables)
		group.GET("getColumns", datasetAPI.GetColumns)
		group.GET("getConnections", datasetAPI.GetConnections)
		group.GET("getQueryLogs", datasetAPI.GetQueryLogs)
		group.POST("parseSQL", datasetAPI.ParseSQL)
	}
}
