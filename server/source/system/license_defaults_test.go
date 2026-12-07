package system

import (
	"testing"

	"github.com/kumo-group/koauth/internal/testutil"
	sysModel "github.com/kumo-group/koauth/model/system"
)

func TestCustomFormIsPartOfLicenseDefaults(t *testing.T) {
	apiKeys := map[string]bool{}
	for _, api := range licenseAPIEntities() {
		apiKeys[api.Method+" "+api.Path] = true
	}
	for _, api := range customFormLicenseAPIs() {
		if !apiKeys[api.Method+" "+api.Path] {
			t.Fatalf("默认 API 数据缺少 %s %s", api.Method, api.Path)
		}
	}
	rules := map[string]bool{}
	for _, rule := range licenseCasbinRules() {
		rules[rule.V0+" "+rule.V2+" "+rule.V1] = true
	}
	for _, api := range customFormLicenseAPIs() {
		if !rules["888 "+api.Method+" "+api.Path] {
			t.Fatalf("默认 Casbin 数据缺少 888 的 %s %s", api.Method, api.Path)
		}
	}

	db := testutil.NewMemoryDB(t, &sysModel.SysBaseMenu{}, &sysModel.SysBaseMenuBtn{})
	menus, err := initializeBusinessMenus(db)
	if err != nil {
		t.Fatalf("初始化业务菜单失败: %v", err)
	}
	byName := map[string]sysModel.SysBaseMenu{}
	for _, menu := range menus {
		byName[menu.Name] = menu
	}
	parent, ok := byName["customFormCenter"]
	if !ok {
		t.Fatalf("默认菜单数据缺少 customFormCenter")
	}
	for _, name := range []string{"customFormList", "customFormEditor", "customFormFill", "customFormSubmissions"} {
		menu, exists := byName[name]
		if !exists {
			t.Fatalf("默认菜单数据缺少 %s", name)
		}
		if menu.ParentId != parent.ID {
			t.Fatalf("菜单 %s 的父级 = %d, 期望 %d", name, menu.ParentId, parent.ID)
		}
	}
	if byName["customFormList"].Hidden {
		t.Fatalf("表单管理菜单不应隐藏")
	}
	for _, name := range []string{"customFormEditor", "customFormFill", "customFormSubmissions"} {
		if !byName[name].Hidden {
			t.Fatalf("工作区菜单 %s 必须隐藏", name)
		}
	}
}

// customFormLicenseAPIs 只用于断言默认数据覆盖插件实际注册的接口。
func customFormLicenseAPIs() []sysModel.SysApi {
	return []sysModel.SysApi{
		{Path: "/customForm/definition", Method: "POST"},
		{Path: "/customForm/definition", Method: "PUT"},
		{Path: "/customForm/definition", Method: "GET"},
		{Path: "/customForm/definitions", Method: "GET"},
		{Path: "/customForm/publish", Method: "POST"},
		{Path: "/customForm/versions", Method: "GET"},
		{Path: "/customForm/activateVersion", Method: "POST"},
		{Path: "/customForm/archive", Method: "PUT"},
		{Path: "/customForm/runtime", Method: "GET"},
		{Path: "/customForm/submissions", Method: "POST"},
		{Path: "/customForm/submissions", Method: "GET"},
		{Path: "/customForm/submission", Method: "GET"},
		{Path: "/customForm/submissions/export", Method: "GET"},
	}
}
