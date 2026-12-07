package main

import (
	"path/filepath"

	"github.com/kumo-group/koauth/plugin/notify/model"
	"gorm.io/gen"
)

//go:generate go mod tidy
//go:generate go mod download
//go:generate go run gen.go

func main() {
	generator := gen.NewGenerator(gen.Config{
		OutPath: filepath.Join("..", "..", "..", "notify", "blender", "model", "dao"),
		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface,
	})
	generator.ApplyBasic(
		new(model.Template),
		new(model.Message),
		new(model.Delivery),
		new(model.Preference),
		new(model.QuietHours),
		new(model.ChannelConfig),
		new(model.NotifyConfig),
	)
	generator.Execute()
}
