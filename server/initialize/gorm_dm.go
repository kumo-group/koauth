package initialize

import (
	"time"

	dm "github.com/nfjBill/gorm-driver-dm"

	"github.com/kumo-group/koauth/core/config"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/initialize/internal"
	"gorm.io/gorm"
)

func GormDm() *gorm.DB {
	return initDmDatabase(global.KMA_CONFIG.Dm)
}

func GormDmByConfig(d config.Dm) *gorm.DB {
	return initDmDatabase(d)
}

func initDmDatabase(d config.Dm) *gorm.DB {
	if d.Dbname == "" {
		return nil
	}

	db, err := gorm.Open(dm.Open(d.Dsn()), internal.Gorm.Config(d.GeneralDB))
	if err != nil {
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxIdleConns(d.MaxIdleConns)
	sqlDB.SetMaxOpenConns(d.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(d.ConnMaxLifetime) * time.Second)
	return db
}
