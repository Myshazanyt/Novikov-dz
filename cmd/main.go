package main

import (
	"Myshazanyt/Novikov-dz/config"
	"Myshazanyt/Novikov-dz/internal/pages"
	"Myshazanyt/Novikov-dz/pkg/logger"

	slogfiber "github.com/samber/slog-fiber"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	config.Init()
	config.NewDatabaseConfig()
	loadConfig := config.NewLogConfig()
	customLogger := logger.NewLogger(loadConfig)

	app := fiber.New()

	app.Use(slogfiber.New(customLogger))

	app.Use(recover.New())
	app.Static("/public", "./public")

	pages.NewPagesHandler(app, customLogger)

	app.Listen(":3000")
}
