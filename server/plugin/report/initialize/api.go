package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Api(_ context.Context) { utils.RegisterApis(apiEntities()...) }

func apiEntities() []system.SysApi {
	return []system.SysApi{
		{Path: "/report/createReport", Description: "创建报表", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/updateReport", Description: "更新报表", ApiGroup: "自定义报表", Method: "PUT"},
		{Path: "/report/deleteReport", Description: "删除报表", ApiGroup: "自定义报表", Method: "DELETE"},
		{Path: "/report/publishReport", Description: "发布报表", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/setReportEnabled", Description: "启停报表", ApiGroup: "自定义报表", Method: "PUT"},
		{Path: "/report/rollbackReport", Description: "回滚报表", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/getReportList", Description: "获取报表列表", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/findReport", Description: "获取报表详情", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/previewReport", Description: "预览报表", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/createExport", Description: "创建报表导出任务", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/cancelRun", Description: "取消报表任务", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/getRunList", Description: "获取报表任务列表", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/findRun", Description: "获取报表任务详情", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/downloadArtifact", Description: "下载报表文件", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/saveSchedule", Description: "保存报表调度", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/deleteSchedule", Description: "删除报表调度", ApiGroup: "自定义报表", Method: "DELETE"},
		{Path: "/report/getScheduleList", Description: "获取报表调度", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/copyReport", Description: "复制报表", ApiGroup: "自定义报表", Method: "POST"},
		{Path: "/report/getRevisionList", Description: "获取报表版本", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/getReportConfig", Description: "获取报表运行配置", ApiGroup: "自定义报表", Method: "GET"},
		{Path: "/report/updateReportConfig", Description: "更新报表运行配置", ApiGroup: "自定义报表", Method: "PUT"},
	}
}
