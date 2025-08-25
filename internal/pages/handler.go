package pages

import (
	"Myshazanyt/Novikov-dz/pkg/tadapter"
	"Myshazanyt/Novikov-dz/views"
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
	router.Get("/", h.home)
}

func (h *PagesHandler) home(c *fiber.Ctx) error {
	component := views.Main()
	return tadapter.Render(c, component)
}
