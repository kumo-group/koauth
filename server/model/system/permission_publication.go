package system

import (
	"context"
	"errors"
	"strconv"
	"sync"

	"github.com/kumo-group/koauth/core/global"
	"go.uber.org/zap"
)

var errPermissionPolicyStale = errors.New("权限策略版本未同步")

// permissionPublication serializes local policy writers with enforcer reloads
// and tracks which role revisions the in-process enforcer has loaded.
var permissionPublication = struct {
	sync.RWMutex
	loaded map[uint]uint64
}{loaded: make(map[uint]uint64)}

// permissionPolicyReload is a seam for fault-injection tests. Callers hold the
// publication lock. Versions are captured before the policy read: taking them
// after the read could label an older policy with a concurrent writer's version.
var permissionPolicyReload = reloadPermissionPolicy

func permissionVersions(ctx context.Context) (map[uint]uint64, error) {
	if global.KMA_DB == nil {
		return nil, errors.New("权限数据库未初始化")
	}
	var roles []SysAuthority
	if err := global.KMA_DB.WithContext(ctx).Select("authority_id", "permission_revision").Find(&roles).Error; err != nil {
		return nil, err
	}
	versions := make(map[uint]uint64, len(roles))
	for _, role := range roles {
		versions[role.AuthorityId] = role.PermissionRevision
	}
	return versions, nil
}

func reloadPermissionPolicy() error {
	versions, err := permissionVersions(context.Background())
	if err != nil {
		return err
	}
	// Ensure the lazy initializer cannot replace a freshly published instance.
	GetCasbin()
	e, err := newCasbinEnforcer()
	if err != nil {
		return err
	}
	enforcerMu.Lock()
	syncedCachedEnforcer = e
	enforcerMu.Unlock()
	permissionPublication.loaded = versions
	return nil
}

// WithPermissionPublication serializes local policy writers with authorization
// checks. write must commit its complete database transaction before returning.
//
// A committed write is never rolled back because a local reload failed: the
// loaded versions stay stale, so the next authorization check detects the
// mismatch, blocks until a successful reload and retries.
func WithPermissionPublication(roleIDs []uint, write func() error) error {
	permissionPublication.Lock()
	defer permissionPublication.Unlock()
	if err := write(); err != nil {
		return err
	}
	if err := permissionPolicyReload(); err != nil {
		zap.L().Error("权限策略重载失败，将在下次鉴权时重试",
			zap.Uints("authority_ids", roleIDs), zap.Error(err))
	}
	return nil
}

// ReloadPermissionPolicy rebuilds the in-process enforcer from committed state.
func ReloadPermissionPolicy() error {
	permissionPublication.Lock()
	defer permissionPublication.Unlock()
	return permissionPolicyReload()
}

func permissionRoleVersion(ctx context.Context, authorityID uint) (uint64, error) {
	if global.KMA_DB == nil {
		return 0, errors.New("权限数据库未初始化")
	}
	var role SysAuthority
	if err := global.KMA_DB.WithContext(ctx).Select("authority_id", "permission_revision").
		First(&role, "authority_id = ?", authorityID).Error; err != nil {
		return 0, err
	}
	return role.PermissionRevision, nil
}

// PermissionRevision returns the shared committed revision for client refresh.
func PermissionRevision(ctx context.Context, authorityID uint) (uint64, error) {
	return permissionRoleVersion(ctx, authorityID)
}

// publicationCurrent reports whether the loaded policy covers the role's
// committed revision. Callers must hold the publication lock.
func publicationCurrent(ctx context.Context, authorityID uint) bool {
	version, err := permissionRoleVersion(ctx, authorityID)
	if err != nil {
		return false
	}
	loaded, exists := permissionPublication.loaded[authorityID]
	return exists && loaded == version
}

func enforcePermission(authorityID uint, path, method string) (bool, error) {
	e := GetCasbin()
	if e == nil {
		return false, errors.New("casbin enforcer 初始化失败")
	}
	return e.Enforce(strconv.FormatUint(uint64(authorityID), 10), path, method)
}

// enforceWithFreshPolicy reloads the policy and then enforces. It retries once
// when a concurrent writer commits between the reload and the version check.
func enforceWithFreshPolicy(ctx context.Context, authorityID uint, path, method string) (bool, error) {
	permissionPublication.Lock()
	defer permissionPublication.Unlock()
	for attempt := 0; attempt < 2; attempt++ {
		if publicationCurrent(ctx, authorityID) {
			return enforcePermission(authorityID, path, method)
		}
		if err := permissionPolicyReload(); err != nil {
			return false, err
		}
	}
	return false, errPermissionPolicyStale
}

// EnforcePublishedPermission checks the shared database version on every
// request. Another server's committed change triggers a reload before Enforce;
// database/reload errors fail closed rather than trusting a stale allow cache.
func EnforcePublishedPermission(ctx context.Context, authorityID uint, path, method string) (bool, error) {
	permissionPublication.RLock()
	if !publicationCurrent(ctx, authorityID) {
		permissionPublication.RUnlock()
		return enforceWithFreshPolicy(ctx, authorityID, path, method)
	}
	allowed, err := enforcePermission(authorityID, path, method)
	permissionPublication.RUnlock()
	if err != nil {
		return false, err
	}
	// Re-check after Enforce to narrow the window where a decision taken from
	// an older policy is returned.
	permissionPublication.RLock()
	current := publicationCurrent(ctx, authorityID)
	permissionPublication.RUnlock()
	if !current {
		return enforceWithFreshPolicy(ctx, authorityID, path, method)
	}
	return allowed, nil
}
