package system

import "time"

// SysPermissionMetadataSeed records a one-time bootstrap grant. The marker is
// committed with its source grants so restart never revives a revoked grant.
type SysPermissionMetadataSeed struct {
	Key         string    `gorm:"primaryKey;size:100"`
	AuthorityId uint      `gorm:"not null"`
	SeededAt    time.Time `gorm:"not null"`
}
