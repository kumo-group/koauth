package system

import (
	"context"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/model/request"
	model "github.com/kumo-group/koauth/model/system"
	utilsAst "github.com/kumo-group/koauth/utils/ast"
)

func TestPluginInitializeGormInjectionCarriesBusinessDB(t *testing.T) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller() failed")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(currentFile), "..", "..", ".."))

	oldRoot := global.KMA_CONFIG.AutoCode.Root
	oldServer := global.KMA_CONFIG.AutoCode.Server
	oldModule := global.KMA_CONFIG.AutoCode.Module
	global.KMA_CONFIG.AutoCode.Root = repoRoot
	global.KMA_CONFIG.AutoCode.Server = "server"
	global.KMA_CONFIG.AutoCode.Module = "github.com/kumo-group/koauth"
	defer func() {
		global.KMA_CONFIG.AutoCode.Root = oldRoot
		global.KMA_CONFIG.AutoCode.Server = oldServer
		global.KMA_CONFIG.AutoCode.Module = oldModule
	}()

	info := request.AutoCode{
		Package:         "demoPlugin",
		PackageName:     "demo",
		HumpPackageName: "demo",
		StructName:      "Demo",
		Abbreviation:    "demo",
		BusinessDB:      "bizdb",
		GenerateServer:  true,
	}
	entity := model.SysAutoCodePackage{
		Template:    "plugin",
		PackageName: info.Package,
	}

	_, asts, _, err := AutoCodePackage.templates(context.Background(), entity, info, false)
	if err != nil {
		t.Fatalf("templates() error = %v", err)
	}

	var pluginInitializeGorm *utilsAst.PluginInitializeGorm
	for _, injection := range asts {
		if candidate, ok := injection.(*utilsAst.PluginInitializeGorm); ok {
			pluginInitializeGorm = candidate
			break
		}
	}
	if pluginInitializeGorm == nil {
		t.Fatal("expected plugin initialize gorm injection")
	}

	businessField := reflect.ValueOf(pluginInitializeGorm).Elem().FieldByName("Business")
	if !businessField.IsValid() || businessField.String() != info.BusinessDB {
		t.Fatalf("expected PluginInitializeGorm.Business = %q, got %v", info.BusinessDB, businessField)
	}
}
