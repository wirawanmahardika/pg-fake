package auth

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/wirawan/pg-fake/internal/modules/auth/ui"
	"github.com/wirawan/pg-fake/internal/platform/middleware"
	platformui "github.com/wirawan/pg-fake/internal/platform/ui"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(app *fiber.App) {
	app.Get("/admin/login", h.ShowLogin)
	app.Post("/admin/login", h.HandleLogin)
	app.Post("/admin/logout", h.HandleLogout)
}

func (h *Handler) ShowLogin(c *fiber.Ctx) error {
	return platformui.Render(c, fiber.StatusOK, ui.LoginPage(""))
}

func (h *Handler) HandleLogin(c *fiber.Ctx) error {
	username := c.FormValue("username")
	password := c.FormValue("password")

	token, err := h.service.Login(username, password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return platformui.Render(c, fiber.StatusUnauthorized, ui.LoginPage(err.Error()))
		}
		return platformui.Render(c, fiber.StatusInternalServerError, ui.LoginPage("terjadi kesalahan sistem"))
	}

	c.Cookie(&fiber.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
		SameSite: "Lax",
		Path:     "/",
	})

	return c.Redirect("/admin")
}

func (h *Handler) HandleLogout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
		SameSite: "Lax",
		Path:     "/",
	})
	return c.Redirect("/admin/login")
}
