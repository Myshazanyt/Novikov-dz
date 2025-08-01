package main

import (
	"Myshazanyt/Novikov-dz/config"
	"Myshazanyt/Novikov-dz/internal/pages"
	"Myshazanyt/Novikov-dz/pkg/logger"

	slogfiber "github.com/samber/slog-fiber"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

func main() {
	config.Init()
	config.NewDatabaseConfig()
	loadConfig := config.NewLogConfig()
	customLogger := logger.NewLogger(loadConfig)
	engine := html.New("./html", ".html")

	app := fiber.New(fiber.Config{
		Views: engine,
	})
	app.Use(slogfiber.New(customLogger))

	pages.NewPagesHandler(app, customLogger)

	app.Listen(":3000")
}
