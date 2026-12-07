package system

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/kumo-group/koauth/model/common"
	dm "github.com/nfjBill/gorm-driver-dm"

	"github.com/google/uuid"
	"github.com/gookit/color"
	"github.com/kumo-group/koauth/core/config"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/request"
	"gorm.io/gorm"
)

type DmInitHandler struct{}

func NewDmInitHandler() *DmInitHandler {
	return &DmInitHandler{}
}

func (h DmInitHandler) WriteConfig(ctx context.Context) error {
	c, ok := ctx.Value("config").(config.Dm)
	if !ok {
		return errors.New("dm config invalid")
	}
	global.KMA_CONFIG.System.DbType = Dm
	global.KMA_CONFIG.Dm = c
	global.KMA_CONFIG.JWT.SigningKey = uuid.New().String()
	for key, value := range common.StructToMap(global.KMA_CONFIG) {
		global.KMA_VP.Set(key, value)
	}
	global.KMA_ACTIVE_DBNAME = &c.Dbname
	return global.KMA_VP.WriteConfig()
}

func (h DmInitHandler) EnsureDB(ctx context.Context, conf *request.InitDB) (context.Context, error) {
	if dbType, ok := ctx.Value("dbtype").(string); !ok || dbType != Dm {
		return ctx, ErrDBTypeMismatch
	}

	c := conf.ToDmConfig()
	next := context.WithValue(ctx, "config", c)
	if c.Dbname == "" {
		return next, nil
	}

	db, err := gorm.Open(dm.Open(c.Dsn()), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	if err != nil {
		return ctx, err
	}
	global.KMA_CONFIG.AutoCode.Root, _ = filepath.Abs("..")
	return context.WithValue(next, "db", db), nil
}

func (h DmInitHandler) InitTables(ctx context.Context, inits initSlice) error {
	return createTables(ctx, inits)
}

func (h DmInitHandler) InitData(ctx context.Context, inits initSlice) error {
	next, cancel := context.WithCancel(ctx)
	defer cancel()
	for _, init := range inits {
		if init.DataInserted(next) {
			color.Info.Printf(InitDataExist, Dm, init.InitializerName())
			continue
		}
		updated, err := init.InitializeData(next)
		if err != nil {
			color.Info.Printf(InitDataFailed, Dm, init.InitializerName(), err)
			return err
		}
		next = updated
		color.Info.Printf(InitDataSuccess, Dm, init.InitializerName())
	}
	color.Info.Printf(InitSuccess, Dm)
	return nil
}
