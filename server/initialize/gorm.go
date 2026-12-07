package initialize

import (
	"os"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/example"
	"github.com/kumo-group/koauth/model/media"
	"github.com/kumo-group/koauth/model/system"
	systemService "github.com/kumo-group/koauth/service/system"
	"gorm.io/gorm"
)

func Gorm() *gorm.DB {
	switch global.KMA_CONFIG.System.DbType {
	case "mysql":
		global.KMA_ACTIVE_DBNAME = &global.KMA_CONFIG.Mysql.Dbname
		return GormMysql()
	case "pgsql":
		global.KMA_ACTIVE_DBNAME = &global.KMA_CONFIG.Pgsql.Dbname
		return GormPgSql()
	case "oracle":
		global.KMA_ACTIVE_DBNAME = &global.KMA_CONFIG.Oracle.Dbname
		return GormOracle()
	case "mssql":
		global.KMA_ACTIVE_DBNAME = &global.KMA_CONFIG.Mssql.Dbname
		return GormMssql()
	case "sqlite":
		global.KMA_ACTIVE_DBNAME = &global.KMA_CONFIG.Sqlite.Dbname
		return GormSqlite()
	case "dm":
		global.KMA_ACTIVE_DBNAME = &global.KMA_CONFIG.Dm.Dbname
		return GormDm()
	case "kingbase":
		global.KMA_ACTIVE_DBNAME = &global.KMA_CONFIG.Kingbase.Dbname
		return GormKingbase()
	default:
		global.KMA_ACTIVE_DBNAME = &global.KMA_CONFIG.Mysql.Dbname
		return GormMysql()
	}
}

func RegisterTables() {
	if global.KMA_CONFIG.System.DisableAutoMigrate {
		logger.Bg().Mod("system").Info("auto-migrate is disabled, skipping table registration")
		ensurePermissionMetadata()
		return
	}

	db := global.KMA_DB
	tables := []interface{}{
		adapter.CasbinRule{},

		system.SysApi{},
		system.SysIgnoreApi{},
		system.SysUser{},
		system.SysBaseMenu{},
		system.JwtBlacklist{},
		system.SysAuthority{},
		system.SysDepartment{},
		system.SysPosition{},
		system.SysDataAccessLog{},
		system.SysAuthorityDepartment{},
		system.SysDictionary{},
		system.SysOperationRecord{},
		system.SysAutoCodeHistory{},
		system.SysDictionaryDetail{},
		system.SysBaseMenuParameter{},
		system.SysBaseMenuBtn{},
		system.SysAuthorityBtn{},
		system.SysAutoCodePackage{},
		system.SysExportTemplate{},
		system.Condition{},
		system.JoinTemplate{},
		system.SysParams{},
		system.SysSecurityConfig{},
		system.SysVersion{},
		system.SysError{},
		system.SysApiToken{},
		system.SysLoginLog{},
		system.SysTimedTask{},
		system.SysTimedTaskLog{},

		example.ExaCustomer{},
		media.MediaUpload{},
		media.MediaUploadChunk{},
		media.FileUploadAndDownload{},
		media.AttachmentCategory{},
	}
	tables = append(tables, systemService.PermissionSourceModels()...)
	err := db.AutoMigrate(tables...)
	if err != nil {
		logger.Bg().Mod("system").Err(err).Error("register table failed")
		os.Exit(1)
	}

	err = bizModel()

	if err != nil {
		logger.Bg().Mod("system").Err(err).Error("register biz_table failed")
		os.Exit(1)
	}
	ensurePermissionMetadata()
	logger.Bg().Mod("system").Info("register table success")
}

func ensureLogViewerMetadata() {
	if err := EnsureLogViewerData(); err != nil {
		logger.Bg().Mod("log-viewer").Err(err).Warn("log viewer metadata seed skipped")
	}
}

func ensurePermissionMetadata() {
	if global.KMA_DB == nil {
		return
	}
	ensureLogViewerMetadata()
	if err := EnsurePermissionGroupData(); err != nil {
		logger.Bg().Mod("permission").Err(err).Error("permission group metadata initialization failed; startup blocked")
		os.Exit(1)
	}
	if _, err := system.ReloadCasbinPolicyIfInitialized(); err != nil {
		logger.Bg().Mod("permission").Err(err).Error("casbin reload after metadata initialization failed")
	}
}
