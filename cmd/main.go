package main

import (
	"Myshazanyt/Novikov-dz/internal/pages"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	pages.NewPagesHandler(app)

	app.Listen(":3000")
}
