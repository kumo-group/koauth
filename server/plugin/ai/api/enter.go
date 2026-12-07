package api

import aiService "github.com/kumo-group/koauth/plugin/ai/service"

type ApiGroup struct {
	CliApi
	McpApi
}

var ApiGroupApp = new(ApiGroup)

var cliService = aiService.ServiceGroupApp.CliService
var mcpService = aiService.ServiceGroupApp.McpService
