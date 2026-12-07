// server/initialize/timed_task.go
package initialize

import (
	"context"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/service/system"
	"github.com/kumo-group/koauth/utils/datascope"
)

// LoadTimedTasks 从 sys_timed_tasks 恢复调度(仅 enabled; 幂等, 可在启动/重载/initdb 后重复调用)。
// 必须在 RegisterTables(建表)之后调用。
func LoadTimedTasks() {
	if global.KMA_DB == nil {
		return
	}
	ctx := datascope.WithSystem(context.Background())
	if err := system.TimedTaskServiceApp.LoadAll(ctx); err != nil {
		logger.Bg().Mod("timedTask").Err(err).Error("定时任务启动加载失败")
	}
}
