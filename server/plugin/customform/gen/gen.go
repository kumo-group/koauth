package main

import (
	"path/filepath"

	"github.com/kumo-group/koauth/plugin/customform/model"
	"gorm.io/gen"
)

//go:generate go mod tidy
//go:generate go mod download
//go:generate go run gen.go

func main() {
	generator := gen.NewGenerator(gen.Config{
		OutPath: filepath.Join("..", "..", "..", "customform", "blender", "model", "dao"),
		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface,
	})
	generator.ApplyBasic(new(model.Definition), new(model.Version), new(model.Submission))
	generator.Execute()
}
