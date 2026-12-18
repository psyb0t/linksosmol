package main

import (
	"flag"

	"github.com/psyb0t/linksosmol/internal/pkg/db/models"
	"gorm.io/gen"
)

func main() {
	out := flag.String("out", "internal/pkg/db/repositories", "output directory")

	flag.Parse()

	generator := gen.NewGenerator(gen.Config{
		OutPath: *out,
		OutFile: "repositories.gen.go",
		Mode:    gen.WithoutContext | gen.WithQueryInterface,
	})
	generator.ApplyBasic(models.Link{})
	generator.Execute()
}
