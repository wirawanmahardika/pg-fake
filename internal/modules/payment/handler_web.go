package payment

import (
	"context"
	"encoding/json"

	"github.com/a-h/templ"
	"github.com/gofiber/fiber/v2"
	"github.com/wirawan/pg-fake/internal/modules/payment/ui"
	platformui "github.com/wirawan/pg-fake/internal/platform/ui"
)

type WebhookSectionRenderer func(ctx context.Context, txID string) templ.Component

type WebHandler struct {
	service        *Service
	renderWebhooks WebhookSectionRenderer
}

func NewWebHandler(service *Service, renderWebhooks WebhookSectionRenderer) *WebHandler {
	return &WebHandler{
		service:        service,
		renderWebhooks: renderWebhooks,
	}
}

func (h *WebHandler) RegisterPublicRoutes(app *fiber.App) {
	app.Get("/pay/:token", h.ShowCheckout)
	app.Post("/pay/:token/select", h.SelectMethod)
	app.Post("/pay/:token/simulate", h.SimulateCheckout)
}

func (h *WebHandler) RegisterAdminRoutes(admin fiber.Router) {
	admin.Get("/transactions", h.ListTransactions)
	admin.Get("/transactions/:id", h.ShowTransactionDetail)
	admin.Post("/transactions/:id/simulate", h.SimulateAdmin)
}

func (h *WebHandler) ShowCheckout(c *fiber.Ctx) error {
	token := c.Params("token")
	tx, m, err := h.service.GetBySnapToken(c.UserContext(), token)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("Halaman pembayaran tidak ditemukan")
	}

	view := toCheckoutView(tx, m, c.Query("embed") == "1")
	return platformui.Render(c, fiber.StatusOK, ui.CheckoutPage(view, ""))
}

func (h *WebHandler) SelectMethod(c *fiber.Ctx) error {
	token := c.Params("token")
	paymentType := c.FormValue("payment_type")
	channel := c.FormValue("channel")
	if paymentType == "" || channel == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Metode pembayaran tidak valid")
	}

	tx, m, err := h.service.SelectPaymentMethod(c.UserContext(), token, paymentType, channel)
	if err != nil {
		if tx != nil {
			view := toCheckoutView(tx, m, false)
			return platformui.Render(c, fiber.StatusOK, ui.CheckoutBody(view, err.Error()))
		}
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}

	view := toCheckoutView(tx, m, false)
	return platformui.Render(c, fiber.StatusOK, ui.CheckoutBody(view, ""))
}

func (h *WebHandler) SimulateCheckout(c *fiber.Ctx) error {
	token := c.Params("token")
	action := c.FormValue("action")

	tx, m, err := h.service.SimulateAction(c.UserContext(), token, action)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}

	view := toCheckoutView(tx, m, false)
	payloadBytes, _ := json.Marshal(BuildMidtransPayload(tx, m))
	view.PayloadJSON = string(payloadBytes)
	return platformui.Render(c, fiber.StatusOK, ui.CheckoutBody(view, ""))
}

func (h *WebHandler) ListTransactions(c *fiber.Ctx) error {
	statusFilter := c.Query("status")
	search := c.Query("q")

	list, err := h.service.List(c.UserContext(), ListFilter{
		Status: statusFilter,
		Search: search,
		Limit:  100,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Gagal memuat transaksi")
	}

	rows := make([]ui.TransactionRowView, 0, len(list))
	for _, tx := range list {
		token := ""
		if tx.SnapToken != nil {
			token = *tx.SnapToken
		}
		rows = append(rows, ui.TransactionRowView{
			ID:             tx.ID,
			OrderID:        tx.OrderID,
			SnapToken:      token,
			GrossAmount:    tx.GrossAmount,
			Status:         tx.Status,
			PaymentType:    tx.PaymentType,
			PaymentChannel: tx.PaymentChannel,
			CustomerName:   tx.CustomerName,
			CreatedAt:      tx.CreatedAt,
		})
	}

	if platformui.IsHTMX(c) {
		return platformui.Render(c, fiber.StatusOK, ui.TransactionTable(rows))
	}
	return platformui.Render(c, fiber.StatusOK, ui.TransactionsPage(rows, statusFilter, search))
}

func (h *WebHandler) ShowTransactionDetail(c *fiber.Ctx) error {
	id := c.Params("id")
	tx, m, err := h.service.GetByID(c.UserContext(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("Transaksi tidak ditemukan")
	}

	var webhookComp templ.Component
	if h.renderWebhooks != nil {
		webhookComp = h.renderWebhooks(c.UserContext(), tx.ID)
	}

	return platformui.Render(c, fiber.StatusOK, ui.TransactionDetailPage(toDetailView(tx, m), webhookComp))
}

func (h *WebHandler) SimulateAdmin(c *fiber.Ctx) error {
	id := c.Params("id")
	action := c.FormValue("action")
	_, _, _ = h.service.SimulateActionByID(c.UserContext(), id, action)
	return c.Redirect("/admin/transactions/" + id)
}

func toCheckoutView(tx *Transaction, m MerchantInfo, isEmbed bool) ui.CheckoutView {
	token := ""
	if tx.SnapToken != nil {
		token = *tx.SnapToken
	}
	items := make([]ui.ItemView, 0, len(tx.Items))
	for _, it := range tx.Items {
		items = append(items, ui.ItemView{
			Name:     it.Name,
			Price:    it.Price,
			Quantity: it.Quantity,
		})
	}
	return ui.CheckoutView{
		Token:           token,
		MerchantName:    m.Name,
		OrderID:         tx.OrderID,
		GrossAmount:     tx.GrossAmount,
		Status:          tx.Status,
		PaymentType:     tx.PaymentType,
		PaymentChannel:  tx.PaymentChannel,
		VANumber:        tx.VANumber,
		QRString:        tx.QRString,
		CustomerName:    tx.CustomerName,
		CustomerEmail:   tx.CustomerEmail,
		FinishURL:       m.FinishURL,
		ExpiryUnix:      tx.ExpiryTime.Unix(),
		ExpiryFormatted: tx.ExpiryTime.Format("02 Jan 2006 15:04:05"),
		IsEmbed:         isEmbed,
		Items:           items,
	}
}

func toDetailView(tx *Transaction, m MerchantInfo) ui.TransactionDetailView {
	token := ""
	if tx.SnapToken != nil {
		token = *tx.SnapToken
	}
	paidStr := ""
	if tx.PaidAt != nil {
		paidStr = tx.PaidAt.Format("02 Jan 2006 15:04:05")
	}
	items := make([]ui.ItemView, 0, len(tx.Items))
	for _, it := range tx.Items {
		items = append(items, ui.ItemView{
			Name:     it.Name,
			Price:    it.Price,
			Quantity: it.Quantity,
		})
	}
	return ui.TransactionDetailView{
		ID:              tx.ID,
		OrderID:         tx.OrderID,
		MerchantName:    m.Name,
		SnapToken:       token,
		GrossAmount:     tx.GrossAmount,
		Status:          tx.Status,
		StatusCode:      tx.StatusCode,
		FraudStatus:     tx.FraudStatus,
		PaymentType:     tx.PaymentType,
		PaymentChannel:  tx.PaymentChannel,
		VANumber:        tx.VANumber,
		QRString:        tx.QRString,
		CustomerName:    tx.CustomerName,
		CustomerEmail:   tx.CustomerEmail,
		ExpiryFormatted: tx.ExpiryTime.Format("02 Jan 2006 15:04:05"),
		PaidFormatted:   paidStr,
		Items:           items,
	}
}
