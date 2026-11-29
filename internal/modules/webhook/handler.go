package webhook

import (
	"context"
	"strconv"

	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v2"
	"github.com/wirawan/pg-fake/internal/modules/webhook/ui"
	platformui "github.com/wirawan/pg-fake/internal/platform/ui"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterAdminRoutes(admin fiber.Router) {
	admin.Post("/webhooks/:id/retry", h.Retry)
}

func (h *Handler) Retry(c *fiber.Ctx) error {
	id64, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid webhook log ID")
	}

	txID, err := h.service.RetryLog(c.UserContext(), uint(id64))
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("Webhook log tidak ditemukan")
	}

	return platformui.Render(c, fiber.StatusOK, h.RenderSection(c.UserContext(), txID))
}

// RenderSection builds the WebhookLogsSection component for embedding in TransactionDetailPage.
func (h *Handler) RenderSection(ctx context.Context, txID string) templ.Component {
	logs, _ := h.service.ListByTransaction(ctx, txID)
	views := make([]ui.WebhookLogView, 0, len(logs))
	for _, l := range logs {
		views = append(views, ui.WebhookLogView{
			ID:             l.ID,
			TargetURL:      l.TargetURL,
			EventStatus:    l.EventStatus,
			RequestPayload: l.RequestPayload,
			ResponseStatus: l.ResponseStatus,
			ResponseBody:   l.ResponseBody,
			Attempt:        l.Attempt,
			IsSuccess:      l.IsSuccess,
			ErrorMessage:   l.ErrorMessage,
			LatencyMs:      l.LatencyMs,
			CreatedAt:      l.CreatedAt,
		})
	}
	return ui.WebhookLogsSection(txID, views)
}
