package main

import (
	"fiberExample/config"
	"fiberExample/internal/pkg/fiber"
	"fiberExample/internal/serviceContainer"
)

func main() {
	cfg := config.NewConfig("./", "APP")
	sc := serviceContainer.New(cfg)
	app := fiber.New(fiber.NewCfgDefault(), sc)
	fiber.Listen(app, sc)
}
