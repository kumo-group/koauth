package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	_ = ctx
	entities := []system.SysApi{
		{Path: "/dataset/createDataset", Description: "创建数据集草稿", ApiGroup: "数据集", Method: "POST"},
		{Path: "/dataset/updateDataset", Description: "更新数据集草稿", ApiGroup: "数据集", Method: "PUT"},
		{Path: "/dataset/deleteDataset", Description: "删除数据集", ApiGroup: "数据集", Method: "DELETE"},
		{Path: "/dataset/getDatasetList", Description: "获取数据集列表", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/findDataset", Description: "获取数据集详情", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/publishDataset", Description: "发布数据集", ApiGroup: "数据集", Method: "POST"},
		{Path: "/dataset/testDataset", Description: "测试数据集草稿", ApiGroup: "数据集", Method: "POST"},
		{Path: "/dataset/describeDataset", Description: "查看数据集契约", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/executeDataset", Description: "执行数据集", ApiGroup: "数据集", Method: "POST"},
		{Path: "/dataset/getTables", Description: "获取数据表", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/getColumns", Description: "获取数据表字段", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/getConnections", Description: "获取数据库连接别名", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/getQueryLogs", Description: "获取数据集查询日志", ApiGroup: "数据集", Method: "GET"},
		{Path: "/dataset/parseSQL", Description: "解析只读 SQL 参数", ApiGroup: "数据集", Method: "POST"},
		{Path: "/dataset/updateDatasetFields", Description: "更新数据集字段", ApiGroup: "数据集", Method: "PUT"},
		{Path: "/dataset/updateDatasetParameters", Description: "更新数据集参数", ApiGroup: "数据集", Method: "PUT"},
		{Path: "/dataset/updateDatasetGrants", Description: "更新数据集授权", ApiGroup: "数据集", Method: "PUT"},
	}
	utils.RegisterApis(entities...)
}
