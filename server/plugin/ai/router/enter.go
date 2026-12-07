package router

import (
	api "github.com/kumo-group/koauth/api/v1"
	aiApi "github.com/kumo-group/koauth/plugin/ai/api"
)

type RouterGroup struct {
	CliRouter
	SkillsRouter
	McpRouter
	McpApiRouter
}

var (
	cliApi              = aiApi.ApiGroupApp.CliApi
	mcpApi              = aiApi.ApiGroupApp.McpApi
	skillsApi           = api.ApiGroupApp.SystemApiGroup.SkillsApi
	autoCodeTemplateApi = api.ApiGroupApp.SystemApiGroup.AutoCodeTemplateApi
)

var RouterGroupApp = new(RouterGroup)
