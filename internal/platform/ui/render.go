package ui

import (
	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v2"
)

// Render renders a templ.Component into the Fiber HTTP response.
func Render(c *fiber.Ctx, status int, component templ.Component) error {
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	c.Status(status)
	return component.Render(c.UserContext(), c.Response().BodyWriter())
}

// IsHTMX reports whether the request originated from HTMX.
func IsHTMX(c *fiber.Ctx) bool {
	return c.Get("HX-Request") == "true"
}
