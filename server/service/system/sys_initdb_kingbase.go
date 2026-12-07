package system

import (
	"context"
	"errors"
	"path/filepath"

	kingbase "github.com/heqiang6/gorm-kingbase-driver"
	"github.com/kumo-group/koauth/model/common"

	"github.com/google/uuid"
	"github.com/gookit/color"
	"github.com/kumo-group/koauth/core/config"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/request"
	"gorm.io/gorm"
)

type KingbaseInitHandler struct{}

func NewKingbaseInitHandler() *KingbaseInitHandler {
	return &KingbaseInitHandler{}
}

func (h KingbaseInitHandler) WriteConfig(ctx context.Context) error {
	c, ok := ctx.Value("config").(config.Kingbase)
	if !ok {
		return errors.New("kingbase config invalid")
	}
	global.KMA_CONFIG.System.DbType = Kingbase
	global.KMA_CONFIG.Kingbase = c
	global.KMA_CONFIG.JWT.SigningKey = uuid.New().String()
	for key, value := range common.StructToMap(global.KMA_CONFIG) {
		global.KMA_VP.Set(key, value)
	}
	global.KMA_ACTIVE_DBNAME = &c.Dbname
	return global.KMA_VP.WriteConfig()
}

func (h KingbaseInitHandler) EnsureDB(ctx context.Context, conf *request.InitDB) (context.Context, error) {
	if dbType, ok := ctx.Value("dbtype").(string); !ok || dbType != Kingbase {
		return ctx, ErrDBTypeMismatch
	}

	c := conf.ToKingbaseConfig()
	next := context.WithValue(ctx, "config", c)
	if c.Dbname == "" {
		return next, nil
	}

	db, err := gorm.Open(kingbase.Open(c.Dsn()), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	if err != nil {
		return ctx, err
	}
	global.KMA_CONFIG.AutoCode.Root, _ = filepath.Abs("..")
	return context.WithValue(next, "db", db), nil
}

func (h KingbaseInitHandler) InitTables(ctx context.Context, inits initSlice) error {
	return createTables(ctx, inits)
}

func (h KingbaseInitHandler) InitData(ctx context.Context, inits initSlice) error {
	next, cancel := context.WithCancel(ctx)
	defer cancel()
	for _, init := range inits {
		if init.DataInserted(next) {
			color.Info.Printf(InitDataExist, Kingbase, init.InitializerName())
			continue
		}
		updated, err := init.InitializeData(next)
		if err != nil {
			color.Info.Printf(InitDataFailed, Kingbase, init.InitializerName(), err)
			return err
		}
		next = updated
		color.Info.Printf(InitDataSuccess, Kingbase, init.InitializerName())
	}
	color.Info.Printf(InitSuccess, Kingbase)
	return nil
}
