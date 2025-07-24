package pages

import "github.com/gofiber/fiber/v2"

type PagesHandler struct {
	router fiber.Router
}

func NewPagesHandler(router fiber.Router) {
	h := &PagesHandler{
		router: router,
	}
	router.Get("/", h.hello)
}

func (h *PagesHandler) hello(c *fiber.Ctx) error {
	return c.SendString("Handler is working")
}
