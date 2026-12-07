package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Api(_ context.Context) {
	utils.RegisterApis(
		system.SysApi{Path: "/customForm/definition", Description: "创建自定义表单", ApiGroup: "自定义表单", Method: "POST"},
		system.SysApi{Path: "/customForm/definition", Description: "保存自定义表单", ApiGroup: "自定义表单", Method: "PUT"},
		system.SysApi{Path: "/customForm/definition", Description: "获取自定义表单详情", ApiGroup: "自定义表单", Method: "GET"},
		system.SysApi{Path: "/customForm/definitions", Description: "获取自定义表单列表", ApiGroup: "自定义表单", Method: "GET"},
		system.SysApi{Path: "/customForm/publish", Description: "发布自定义表单", ApiGroup: "自定义表单", Method: "POST"},
		system.SysApi{Path: "/customForm/versions", Description: "获取自定义表单版本", ApiGroup: "自定义表单", Method: "GET"},
		system.SysApi{Path: "/customForm/activateVersion", Description: "切换自定义表单版本", ApiGroup: "自定义表单", Method: "POST"},
		system.SysApi{Path: "/customForm/archive", Description: "归档自定义表单", ApiGroup: "自定义表单", Method: "PUT"},
		system.SysApi{Path: "/customForm/runtime", Description: "获取已发布表单", ApiGroup: "自定义表单", Method: "GET"},
		system.SysApi{Path: "/customForm/submissions", Description: "提交自定义表单", ApiGroup: "自定义表单", Method: "POST"},
		system.SysApi{Path: "/customForm/submissions", Description: "获取表单提交记录", ApiGroup: "自定义表单", Method: "GET"},
		system.SysApi{Path: "/customForm/submission", Description: "获取表单提交详情", ApiGroup: "自定义表单", Method: "GET"},
		system.SysApi{Path: "/customForm/submissions/export", Description: "导出表单提交记录", ApiGroup: "自定义表单", Method: "GET"},
	)
}
