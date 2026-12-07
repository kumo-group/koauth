package initialize

import (
	"time"

	kingbase "github.com/heqiang6/gorm-kingbase-driver"

	"github.com/kumo-group/koauth/core/config"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/initialize/internal"
	"gorm.io/gorm"
)

func GormKingbase() *gorm.DB {
	return initKingbaseDatabase(global.KMA_CONFIG.Kingbase)
}

func GormKingbaseByConfig(k config.Kingbase) *gorm.DB {
	return initKingbaseDatabase(k)
}

func initKingbaseDatabase(k config.Kingbase) *gorm.DB {
	if k.Dbname == "" {
		return nil
	}

	db, err := gorm.Open(kingbase.Open(k.Dsn()), internal.Gorm.Config(k.GeneralDB))
	if err != nil {
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxIdleConns(k.MaxIdleConns)
	sqlDB.SetMaxOpenConns(k.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(k.ConnMaxLifetime) * time.Second)
	return db
}
