package mcpTool

import (
	"context"

	"github.com/kumo-group/koauth/model/common"
	systemReq "github.com/kumo-group/koauth/model/request"
	model "github.com/kumo-group/koauth/model/system"
)

func fetchAutoCodePackages(ctx context.Context) ([]model.SysAutoCodePackage, error) {
	resp, err := postUpstream[map[string][]model.SysAutoCodePackage](ctx, "/autoCode/getPackage", map[string]any{})
	if err != nil {
		return nil, err
	}
	return resp.Data["pkgs"], nil
}

func fetchAutoCodeHistories(ctx context.Context) ([]model.SysAutoCodeHistory, error) {
	resp, err := postUpstream[pageResultData[[]model.SysAutoCodeHistory]](ctx, "/autoCode/getSysHistory", common.PageInfo{
		Page:     1,
		PageSize: 10000,
	})
	if err != nil {
		return nil, err
	}
	return resp.Data.List, nil
}

func createAutoCodePackage(ctx context.Context, info *systemReq.SysAutoCodePackageCreate) error {
	_, err := postUpstream[map[string]any](ctx, "/autoCode/createPackage", info)
	return err
}

func createAutoCodeModule(ctx context.Context, info systemReq.AutoCode) error {
	_, err := postUpstream[map[string]any](ctx, "/autoCode/createTemp", info)
	return err
}

func deleteAutoCodePackage(ctx context.Context, id uint) error {
	_, err := postUpstream[map[string]any](ctx, "/autoCode/delPackage", common.GetById{ID: int(id)})
	return err
}

func deleteAutoCodeHistory(ctx context.Context, id uint) error {
	_, err := postUpstream[map[string]any](ctx, "/autoCode/delSysHistory", common.GetById{ID: int(id)})
	return err
}
