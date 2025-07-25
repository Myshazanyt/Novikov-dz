package pages

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

type PagesHandler struct {
	router       fiber.Router
	customLogger *slog.Logger
}

func NewPagesHandler(router fiber.Router, customLogger *slog.Logger) {
	h := &PagesHandler{
		router:       router,
		customLogger: customLogger,
	}
	router.Get("/", h.hello)
}

func (h *PagesHandler) hello(c *fiber.Ctx) error {
	h.customLogger.Info("hello", "count", 3)
	return c.SendString("Handler is working")
}
