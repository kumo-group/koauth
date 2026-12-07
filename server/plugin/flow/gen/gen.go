//go:build ignore

package main

import (
	"path/filepath"

	"gorm.io/gen"
)

//go:generate go run gen.go
func main() {
	generator := gen.NewGenerator(gen.Config{
		OutPath: filepath.Join("..", "model", "dao"),
		Mode:    gen.WithDefaultQuery | gen.WithQueryInterface,
	})
	generator.ApplyBasic()
	generator.Execute()
}
