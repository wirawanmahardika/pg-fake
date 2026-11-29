package merchant

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/wirawan/pg-fake/internal/modules/merchant/ui"
	platformui "github.com/wirawan/pg-fake/internal/platform/ui"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterAdminRoutes(admin fiber.Router) {
	admin.Get("/merchants", h.ListPage)
	admin.Post("/merchants", h.Create)
	admin.Post("/merchants/:id/update", h.Update)
	admin.Post("/merchants/:id/toggle", h.ToggleActive)
	admin.Post("/merchants/:id/regenerate-keys", h.RegenerateKeys)
}

func (h *Handler) ListPage(c *fiber.Ctx) error {
	merchants, err := h.service.List(c.UserContext())
	if err != nil {
		return platformui.Render(c, fiber.StatusInternalServerError, ui.MerchantsPage(nil, "Gagal memuat daftar merchant", ""))
	}
	return platformui.Render(c, fiber.StatusOK, ui.MerchantsPage(toViewItems(merchants), "", ""))
}

func (h *Handler) Create(c *fiber.Ctx) error {
	expiryMins, _ := strconv.Atoi(c.FormValue("default_expiry_mins"))
	_, err := h.service.Create(c.UserContext(), CreateInput{
		Name:              c.FormValue("name"),
		NotificationURL:   c.FormValue("notification_url"),
		FinishURL:         c.FormValue("finish_url"),
		UnfinishURL:       c.FormValue("unfinish_url"),
		ErrorURL:          c.FormValue("error_url"),
		DefaultExpiryMins: expiryMins,
	})
	if err != nil {
		merchants, _ := h.service.List(c.UserContext())
		return platformui.Render(c, fiber.StatusBadRequest, ui.MerchantsPage(toViewItems(merchants), err.Error(), ""))
	}
	return c.Redirect("/admin/merchants")
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	expiryMins, _ := strconv.Atoi(c.FormValue("default_expiry_mins"))
	_, err := h.service.Update(c.UserContext(), id, UpdateInput{
		Name:              c.FormValue("name"),
		NotificationURL:   c.FormValue("notification_url"),
		FinishURL:         c.FormValue("finish_url"),
		UnfinishURL:       c.FormValue("unfinish_url"),
		ErrorURL:          c.FormValue("error_url"),
		DefaultExpiryMins: expiryMins,
	})
	if err != nil {
		merchants, _ := h.service.List(c.UserContext())
		return platformui.Render(c, fiber.StatusBadRequest, ui.MerchantsPage(toViewItems(merchants), err.Error(), ""))
	}
	return c.Redirect("/admin/merchants")
}

func (h *Handler) ToggleActive(c *fiber.Ctx) error {
	id := c.Params("id")
	if _, err := h.service.ToggleActive(c.UserContext(), id); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}
	merchants, _ := h.service.List(c.UserContext())
	return platformui.Render(c, fiber.StatusOK, ui.MerchantTable(toViewItems(merchants)))
}

func (h *Handler) RegenerateKeys(c *fiber.Ctx) error {
	id := c.Params("id")
	if _, err := h.service.RegenerateKeys(c.UserContext(), id); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}
	merchants, _ := h.service.List(c.UserContext())
	return platformui.Render(c, fiber.StatusOK, ui.MerchantTable(toViewItems(merchants)))
}

func toViewItems(list []Merchant) []ui.MerchantItem {
	items := make([]ui.MerchantItem, 0, len(list))
	for _, m := range list {
		items = append(items, ui.MerchantItem{
			ID:                m.ID,
			Name:              m.Name,
			MerchantCode:      m.MerchantCode,
			ServerKey:         m.ServerKey,
			ClientKey:         m.ClientKey,
			NotificationURL:   m.NotificationURL,
			FinishURL:         m.FinishURL,
			DefaultExpiryMins: m.DefaultExpiryMins,
			IsActive:          m.IsActive,
		})
	}
	return items
}
