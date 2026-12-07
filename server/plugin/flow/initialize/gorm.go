package initialize

import (
	"context"
	"fmt"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/flow/model"
	"github.com/kumo-group/koauth/plugin/flow/service"
	"github.com/kumo-group/koauth/utils/datascope"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	err := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).AutoMigrate(
		new(model.Flow),
		new(model.Graph),
		new(model.Edge),
		new(model.Node),
		new(model.NodeData),
		new(model.EdgeData),
		new(model.Source),
		new(model.Target),
		new(model.TransitionExample),
		new(model.TransitionExampleStep),
		new(model.FlowTask),
		new(model.FlowTaskComment),
		new(model.FlowVersion),
		new(model.FlowGrant),
		new(model.FlowConfig),
		new(model.FlowDelegation),
		new(model.FlowSerialSequence),
	)
	if err != nil {
		err = errors.Wrap(err, "register flow tables failed")
		zap.L().Error(fmt.Sprintf("%+v", err))
		return
	}
	if err = service.EnsureFlowConfig(ctx); err != nil {
		zap.L().Error(fmt.Sprintf("初始化 flow 运行配置失败: %+v", err))
		return
	}
	if _, ownership, migrateErr := service.MigrateProductionData(ctx); migrateErr != nil {
		zap.L().Error(fmt.Sprintf("迁移 flow 存量数据失败: %+v", migrateErr))
	} else if ownership.Unresolved > 0 {
		zap.L().Warn(fmt.Sprintf("flow 存量实例有 %d 条无法回填归属", ownership.Unresolved))
	}
	if seedErr := SeedDefaultFlows(ctx); seedErr != nil {
		zap.L().Error(fmt.Sprintf("初始化 flow 默认流程失败: %+v", seedErr))
	}
}
