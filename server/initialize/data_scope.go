package initialize

import (
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/service"
	"github.com/kumo-group/koauth/utils/datascope"
)

// RegisterDataScopeCallbacks 为主库及所有多库连接注册数据权限 GORM 回调,
// 并接上审计事件异步落表(sys_data_access_logs)。
// 需在 DB(含 KMA_DBList)初始化完成后调用。
func RegisterDataScopeCallbacks() {
	datascope.RegisterCallbacks(global.KMA_DB)
	for _, db := range global.KMA_DBList {
		datascope.RegisterCallbacks(db)
	}
	auditSvc := &service.ServiceGroupApp.SystemServiceGroup.DataAccessLogService
	datascope.SetAuditHook(auditSvc.Enqueue)
	auditSvc.StartWriter()
}
