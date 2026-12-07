package system

import (
	"sync"
	"time"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	"github.com/kumo-group/koauth/core/global"
	"go.uber.org/zap"
)

var (
	syncedCachedEnforcer *casbin.SyncedCachedEnforcer
	once                 sync.Once
	enforcerMu           sync.RWMutex
)

// GetCasbin 获取casbin实例
func GetCasbin() *casbin.SyncedCachedEnforcer {
	once.Do(func() {
		enforcer, err := newCasbinEnforcer()
		if err != nil {
			zap.L().Error("casbin enforcer 初始化失败", zap.Error(err))
			return
		}
		enforcerMu.Lock()
		syncedCachedEnforcer = enforcer
		enforcerMu.Unlock()
	})
	enforcerMu.RLock()
	defer enforcerMu.RUnlock()
	return syncedCachedEnforcer
}

// ReloadCasbinPolicyIfInitialized reloads policies without creating an
// enforcer during startup metadata reconciliation.
func ReloadCasbinPolicyIfInitialized() (bool, error) {
	enforcerMu.RLock()
	enforcer := syncedCachedEnforcer
	enforcerMu.RUnlock()
	if enforcer == nil {
		return false, nil
	}
	return true, ReloadPermissionPolicy()
}

const casbinModelText = `
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = r.sub == p.sub && keyMatch2(r.obj,p.obj) && r.act == p.act
`

// Build against the current DB connection. Configuration reload can replace
// KMA_DB, so reusing an adapter attached to a closed previous pool is unsafe.
func newCasbinEnforcer() (*casbin.SyncedCachedEnforcer, error) {
	adapter, err := newPermissionPolicyAdapter(global.KMA_DB)
	if err != nil {
		return nil, err
	}
	m, err := model.NewModelFromString(casbinModelText)
	if err != nil {
		return nil, err
	}
	e, err := casbin.NewSyncedCachedEnforcer(m, adapter)
	if err != nil {
		return nil, err
	}
	e.SetExpireTime(time.Hour)
	if err = e.LoadPolicy(); err != nil {
		return nil, err
	}
	if err = e.InvalidateCache(); err != nil {
		return nil, err
	}
	return e, nil
}
