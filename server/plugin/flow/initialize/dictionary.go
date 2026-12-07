package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	pluginUtils "github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

func Dictionary(ctx context.Context) {
	entities := dictionaryEntities()
	if err := upsertFlowDictionaries(ctx, entities); err != nil {
		return
	}
	pluginUtils.RegisterDictionaries(entities...)
}

func dictionaryEntities() []system.SysDictionary {
	return []system.SysDictionary{
		flowDictionary("节点类型", "flow_node_type", "流程画布节点类型", [][2]string{
			{"开始", "start-node"}, {"人工办理", "event-node"}, {"决策", "decision-node"}, {"并行", "parallel-node"},
			{"合并", "merge-node"}, {"HTTP 请求", "http-node"}, {"脚本", "script-node"},
			{"成功结束", "end-success-node"}, {"失败结束", "end-fail-node"},
		}),
		flowDictionary("签署模式", "flow_sign_mode", "人工节点签署模式", [][2]string{{"或签", "any"}, {"会签", "all"}, {"比例会签", "ratio"}}),
		flowDictionary("拒绝判定", "flow_reject_mode", "会签拒绝判定", [][2]string{{"一票否决", "any"}, {"无法达标时拒绝", "impossible"}}),
		flowDictionary("驳回策略", "flow_reject_policy", "人工节点驳回去向", [][2]string{{"终止流程", "terminate"}, {"退回上一人工节点", "to_prev"}, {"退回发起人", "to_start"}, {"退回指定节点", "to_node"}}),
		flowDictionary("任务类型", "flow_task_type", "流程任务类型", [][2]string{{"审批待办", "approve"}, {"抄送待阅", "cc"}}),
		flowDictionary("任务状态", "flow_task_status", "流程任务状态", [][2]string{{"待处理", "pending"}, {"已完成", "done"}, {"已转办", "transferred"}, {"已取消", "canceled"}, {"已过期", "expired"}}),
		flowDictionary("通知协调状态", "flow_notify_state", "Flow 到 Notify 的协调状态", [][2]string{{"待发送", "pending"}, {"发送中", "sending"}, {"已发送", "sent"}, {"待撤回", "recall_pending"}, {"撤回中", "recalling"}, {"已撤回", "recalled"}, {"已跳过", "skipped"}, {"失败", "failed"}}),
		flowDictionary("委托状态", "flow_delegation_status", "委托规则展示状态", [][2]string{{"即将生效", "upcoming"}, {"进行中", "active"}, {"已结束", "ended"}, {"已停用", "disabled"}}),
	}
}

func flowDictionary(name, dictionaryType, description string, values [][2]string) system.SysDictionary {
	enabled := true
	details := make([]system.SysDictionaryDetail, 0, len(values))
	for index, value := range values {
		details = append(details, system.SysDictionaryDetail{Label: value[0], Value: value[1], Status: &enabled, Sort: index + 1})
	}
	return system.SysDictionary{Name: name, Type: dictionaryType, Status: &enabled, Desc: description, SysDictionaryDetails: details}
}
