package system

import (
	"context"

	"github.com/kumo-group/koauth/core/config"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/common"
	"github.com/kumo-group/koauth/model/system"
)

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetSystemConfig
//@description: 读取配置文件
//@return: conf config.Server, err error

type SystemConfigService struct{}

var SystemConfigServiceApp = new(SystemConfigService)

func (systemConfigService *SystemConfigService) GetSystemConfig(ctx context.Context) (conf config.Server, err error) {
	return global.KMA_CONFIG, nil
}

// @description   set system config,
//@author: [piexlmax](https://github.com/piexlmax)
//@function: SetSystemConfig
//@description: 设置配置文件
//@param: system model.System
//@return: err error

func (systemConfigService *SystemConfigService) SetSystemConfig(ctx context.Context, system system.System) (err error) {
	cs := common.StructToMap(system.Config)
	for k, v := range cs {
		global.KMA_VP.Set(k, v)
	}
	err = global.KMA_VP.WriteConfig()
	return err
}

//@author: [SliverHorn](https://github.com/SliverHorn)
//@function: GetServerInfo
//@description: 获取服务器信息
//@return: server *utils.Server, err error

func (systemConfigService *SystemConfigService) GetServerInfo(ctx context.Context) (server *global.Server, err error) {
	var s global.Server
	s.Os = global.InitOS()
	if s.Cpu, err = global.InitCPU(); err != nil {
		logger.WithCtx(ctx).Mod("biz").Field("err", err.Error()).Error("func utils.InitCPU() Failed")
		return &s, err
	}
	if s.Ram, err = global.InitRAM(); err != nil {
		logger.WithCtx(ctx).Mod("biz").Field("err", err.Error()).Error("func utils.InitRAM() Failed")
		return &s, err
	}
	if s.Disk, err = global.InitDisk(); err != nil {
		logger.WithCtx(ctx).Mod("biz").Field("err", err.Error()).Error("func utils.InitDisk() Failed")
		return &s, err
	}

	return &s, nil
}
