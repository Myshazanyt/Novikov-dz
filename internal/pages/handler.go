package pages

import (
	"bytes"
	"html/template"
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
	tmpl, err := template.New("Header category").Parse("{{.Category}}")
	category := []string{"#Еда", "#Животные", "#Машины", "#Спорт", "#Музыка", "#Технологии", "#Прочее"}
	data := struct{ Category []string }{Category: category}
	var tpl bytes.Buffer
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Template error")
	}
	if err := tmpl.Execute(&tpl, data); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Template compile error")
	}
	return c.Send(tpl.Bytes())
}
