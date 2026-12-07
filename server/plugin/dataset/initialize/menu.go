package initialize

import (
	"context"

	"github.com/kumo-group/koauth/model/system"
	"github.com/kumo-group/koauth/plugin/plugin-tool/utils"
)

const datasetAdminAuthorityID = "888"
const legacyDataCenterMenuName = "dataCenter"

func Menu(ctx context.Context) {
	utils.RegisterMenus(menuEntities()...)
}

func menuEntities() []system.SysBaseMenu {
	return []system.SysBaseMenu{
		{
			ParentId: 0, Path: "datasetCenter", Name: "datasetCenter", Component: "view/routerHolder.vue", Sort: 88,
			Meta: system.Meta{Title: "数据中心", Icon: "wallet"},
		},
		{
			Path: "dataset", Name: "dataset", Component: "plugin/dataset/view/index.vue", Sort: 1,
			Meta: system.Meta{Title: "数据管理", Icon: "connection"},
		},
		{
			Path: "datasetGuide", Name: "datasetGuide", Component: "plugin/dataset/view/guide.vue", Sort: 2,
			Meta: system.Meta{Title: "使用说明", Icon: "file-code-2-kma"},
		},
		{
			Path: "datasetEditor", Name: "datasetEditor", Hidden: true, Component: "plugin/dataset/form/editor.vue", Sort: 3,
			Meta: system.Meta{Title: "数据编辑", ActiveName: "dataset"},
		},
	}
}
