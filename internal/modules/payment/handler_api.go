package payment

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/wirawan/pg-fake/internal/platform/middleware"
)

type MerchantExtractor func(local any) (MerchantInfo, bool)

type APIHandler struct {
	service   *Service
	extractor MerchantExtractor
}

func NewAPIHandler(service *Service, extractor MerchantExtractor) *APIHandler {
	return &APIHandler{
		service:   service,
		extractor: extractor,
	}
}

func (h *APIHandler) RegisterRoutes(app *fiber.App, authMiddleware fiber.Handler) {
	snap := app.Group("/snap/v1", authMiddleware)
	snap.Post("/transactions", h.CreateSnapTransaction)

	v2 := app.Group("/v2", authMiddleware)
	v2.Post("/charge", h.ChargeCore)
	v2.Get("/:order_id/status", h.GetStatus)
	v2.Post("/:order_id/cancel", h.Cancel)
	v2.Post("/:order_id/expire", h.Expire)
}

func (h *APIHandler) CreateSnapTransaction(c *fiber.Ctx) error {
	m, ok := h.extractor(c.Locals(middleware.MerchantLocalKey))
	if !ok {
		return midtransError(c, fiber.StatusUnauthorized, "401", "Unauthorized merchant")
	}

	var req SnapRequest
	if err := c.BodyParser(&req); err != nil {
		return midtransError(c, fiber.StatusBadRequest, "400", "Invalid JSON payload")
	}

	resp, err := h.service.CreateSnapTransaction(c.UserContext(), m, req)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *APIHandler) ChargeCore(c *fiber.Ctx) error {
	m, ok := h.extractor(c.Locals(middleware.MerchantLocalKey))
	if !ok {
		return midtransError(c, fiber.StatusUnauthorized, "401", "Unauthorized merchant")
	}

	var req CoreChargeRequest
	if err := c.BodyParser(&req); err != nil {
		return midtransError(c, fiber.StatusBadRequest, "400", "Invalid JSON payload")
	}

	resp, err := h.service.ChargeCore(c.UserContext(), m, req)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *APIHandler) GetStatus(c *fiber.Ctx) error {
	m, ok := h.extractor(c.Locals(middleware.MerchantLocalKey))
	if !ok {
		return midtransError(c, fiber.StatusUnauthorized, "401", "Unauthorized merchant")
	}

	orderID := c.Params("order_id")
	resp, err := h.service.GetStatusByOrderID(c.UserContext(), m, orderID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(resp)
}

func (h *APIHandler) Cancel(c *fiber.Ctx) error {
	m, ok := h.extractor(c.Locals(middleware.MerchantLocalKey))
	if !ok {
		return midtransError(c, fiber.StatusUnauthorized, "401", "Unauthorized merchant")
	}

	orderID := c.Params("order_id")
	resp, err := h.service.CancelByOrderID(c.UserContext(), m, orderID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(resp)
}

func (h *APIHandler) Expire(c *fiber.Ctx) error {
	m, ok := h.extractor(c.Locals(middleware.MerchantLocalKey))
	if !ok {
		return midtransError(c, fiber.StatusUnauthorized, "401", "Unauthorized merchant")
	}

	orderID := c.Params("order_id")
	resp, err := h.service.ExpireByOrderID(c.UserContext(), m, orderID)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(resp)
}

func mapServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, ErrInvalidPayload):
		return midtransError(c, fiber.StatusBadRequest, "400", "transaction_details.order_id and gross_amount are required")
	case errors.Is(err, ErrDuplicateOrderID):
		return midtransError(c, fiber.StatusConflict, "406", "order_id has already been taken")
	case errors.Is(err, ErrTransactionNotFound):
		return midtransError(c, fiber.StatusNotFound, "404", "Transaction doesn't exist.")
	case errors.Is(err, ErrInvalidStateTransition):
		return midtransError(c, fiber.StatusConflict, "412", "Merchant cannot modify the status of the transaction")
	default:
		return midtransError(c, fiber.StatusInternalServerError, "500", "Internal server error")
	}
}

func midtransError(c *fiber.Ctx, httpStatus int, code, message string) error {
	return c.Status(httpStatus).JSON(fiber.Map{
		"status_code":    code,
		"status_message": message,
		"error_messages": []string{message},
	})
}
