package initialize

import (
	"context"
	"encoding/json"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/plugin/notify/model"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/datatypes"
)

// SeedTemplates 播种几个开箱即用的通用模板。按 code 幂等：已存在的不覆盖，
// 便于用户改完模板后重启不被冲掉。
func SeedTemplates(ctx context.Context) {
	systemCtx := datascope.WithSystem(ctx)
	for _, tpl := range seedTemplates() {
		var count int64
		if err := global.KMA_DB.WithContext(systemCtx).Model(new(model.Template)).
			Where("code = ?", tpl.Code).Count(&count).Error; err != nil {
			logger.WithCtx(ctx).Mod("notify").Err(err).Error("检查内置消息模板失败")
			return
		}
		if count > 0 {
			continue
		}
		if err := global.KMA_DB.WithContext(systemCtx).Create(&tpl).Error; err != nil {
			logger.WithCtx(ctx).Mod("notify").Err(err).Error("写入内置消息模板失败")
		}
	}
}

func seedTemplates() []model.Template {
	return []model.Template{
		newSeedTemplate(
			"system_notice", "系统通知", model.CategorySystem,
			[]string{model.ChannelInApp},
			"{{.title}}",
			"{{.content}}",
			[]model.TemplateVar{
				{Name: "title", Label: "标题", Type: "string", Required: true, Example: "系统维护通知"},
				{Name: "content", Label: "内容", Type: "string", Required: true, Example: "系统将于今晚 22:00 进行例行维护。"},
			},
			"通用系统通知，适合不需要外发的站内提示",
		),
		newSeedTemplate(
			"todo_assigned", "待办分配", model.CategoryTodo,
			[]string{model.ChannelInApp, model.ChannelEmail},
			"您有一条新的待办：{{.taskName}}",
			"<p>{{.assignerName}} 分配了一条待办给您。</p><p>待办：<strong>{{.taskName}}</strong></p><p>请及时处理。</p>",
			[]model.TemplateVar{
				{Name: "taskName", Label: "待办名称", Type: "string", Required: true, Example: "费用报销审批"},
				{Name: "assignerName", Label: "分配人", Type: "string", Required: false, Example: "张三"},
			},
			"待办分配通知，站内信与邮件双通道",
		),
		newSeedTemplate(
			"flow_task_assigned", "流程待办到达", model.CategoryTodo,
			[]string{model.ChannelInApp, model.ChannelEmail},
			"待审批：{{.workTitle}}",
			"<p>流程：{{.flowName}}</p><p>单号：{{.serialNo}}</p><p>当前节点：<strong>{{.nodeTitle}}</strong></p><p>请及时处理。</p>",
			flowTaskVars(false),
			"Flow 人工审批任务分配通知",
		),
		newSeedTemplate(
			"flow_task_urged", "流程催办", model.CategoryTodo,
			[]string{model.ChannelInApp, model.ChannelEmail},
			"催办：{{.workTitle}}",
			"<p>流程：{{.flowName}}</p><p>单号：{{.serialNo}}</p><p>当前节点：<strong>{{.nodeTitle}}</strong></p><p>这是第 {{.remindCount}} 次催办，请及时处理。</p>",
			flowTaskVars(true),
			"Flow 待办催办通知，每次催办按次数独立幂等",
		),
		newSeedTemplate(
			"flow_cc_received", "流程抄送到达", model.CategoryTodo,
			[]string{model.ChannelInApp},
			"流程抄送：{{.workTitle}}",
			"<p>流程：{{.flowName}}</p><p>单号：{{.serialNo}}</p><p>来源节点：<strong>{{.nodeTitle}}</strong></p>",
			flowTaskVars(false),
			"Flow 抄送待阅通知",
		),
		newSeedTemplate(
			"flow_work_finished", "流程审批完成", model.CategoryTodo,
			[]string{model.ChannelInApp, model.ChannelEmail},
			"审批完成：{{.workTitle}}",
			"<p>您发起的流程已审批完成。</p><p>流程：{{.flowName}}</p><p>单号：{{.serialNo}}</p>",
			flowWorkVars(),
			"Flow 实例成功完成后通知发起人",
		),
		newSeedTemplate(
			"flow_work_rejected", "流程审批驳回", model.CategoryTodo,
			[]string{model.ChannelInApp, model.ChannelEmail},
			"审批驳回：{{.workTitle}}",
			"<p>您发起的流程已被驳回。</p><p>流程：{{.flowName}}</p><p>单号：{{.serialNo}}</p>",
			flowWorkVars(),
			"Flow 实例终止性驳回后通知发起人",
		),
		newSeedTemplate(
			"announce_published", "公告发布", model.CategoryAnnounce,
			[]string{model.ChannelInApp},
			"公告：{{.title}}",
			"{{.summary}}",
			[]model.TemplateVar{
				{Name: "title", Label: "公告标题", Type: "string", Required: true, Example: "端午节放假安排"},
				{Name: "summary", Label: "公告摘要", Type: "string", Required: false, Example: "6 月 8 日至 6 月 10 日放假。"},
			},
			"公告发布通知",
		),
		newSeedTemplate(
			"alert_triggered", "告警触发", model.CategoryAlert,
			[]string{model.ChannelInApp, model.ChannelWebhook},
			"[{{.level}}] {{.source}} 触发告警",
			"来源：{{.source}}\n级别：{{.level}}\n详情：{{.detail}}",
			[]model.TemplateVar{
				{Name: "source", Label: "告警来源", Type: "string", Required: true, Example: "定时任务"},
				{Name: "level", Label: "告警级别", Type: "string", Required: true, Example: "严重"},
				{Name: "detail", Label: "告警详情", Type: "string", Required: false, Example: "连续 3 次执行失败"},
			},
			"告警通知，站内信与 IM webhook 双通道",
		),
	}
}

func flowTaskVars(includeRemindCount bool) []model.TemplateVar {
	vars := []model.TemplateVar{
		{Name: "flowName", Label: "流程名称", Type: "string", Required: true, Example: "费用报销"},
		{Name: "workTitle", Label: "实例标题", Type: "string", Required: true, Example: "九月差旅报销"},
		{Name: "serialNo", Label: "流程单号", Type: "string", Required: true, Example: "FLOW2026090200001"},
		{Name: "nodeTitle", Label: "节点名称", Type: "string", Required: true, Example: "主管审批"},
	}
	if includeRemindCount {
		vars = append(vars, model.TemplateVar{Name: "remindCount", Label: "催办次数", Type: "number", Required: true, Example: "1"})
	}
	return vars
}

func flowWorkVars() []model.TemplateVar {
	return []model.TemplateVar{
		{Name: "flowName", Label: "流程名称", Type: "string", Required: true, Example: "费用报销"},
		{Name: "workTitle", Label: "实例标题", Type: "string", Required: true, Example: "九月差旅报销"},
		{Name: "serialNo", Label: "流程单号", Type: "string", Required: true, Example: "FLOW2026090200001"},
	}
}

func newSeedTemplate(code, name, category string, channels []string, titleTpl, bodyTpl string, vars []model.TemplateVar, description string) model.Template {
	channelsJSON, _ := json.Marshal(channels)
	varsJSON, _ := json.Marshal(vars)
	return model.Template{
		Code:             code,
		Name:             name,
		Category:         category,
		Channels:         datatypes.JSON(channelsJSON),
		TitleTpl:         titleTpl,
		BodyTpl:          bodyTpl,
		ChannelOverrides: datatypes.JSON([]byte("{}")),
		Vars:             datatypes.JSON(varsJSON),
		Description:      description,
		Enabled:          true,
		Version:          1,
	}
}
