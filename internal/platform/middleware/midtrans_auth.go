package middleware

import (
	"context"
	"encoding/base64"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const MerchantLocalKey = "merchant"

// ServerKeyValidator decouples platform middleware from the merchant module.
type ServerKeyValidator interface {
	AuthenticateServerKey(ctx context.Context, serverKey string) (any, error)
}

// MidtransBasicAuth validates HTTP Basic Auth using the merchant's Server Key.
// Midtrans sends Authorization: Basic base64(serverKey + ":").
func MidtransBasicAuth(validator ServerKeyValidator) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get(fiber.HeaderAuthorization)
		if !strings.HasPrefix(authHeader, "Basic ") {
			return midtransUnauthorized(c, "Access denied due to unauthorized transaction, please check client or server key")
		}

		encoded := strings.TrimPrefix(authHeader, "Basic ")
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
		if err != nil {
			return midtransUnauthorized(c, "Invalid Basic Authorization header")
		}

		serverKey, _, _ := strings.Cut(string(decoded), ":")
		serverKey = strings.TrimSpace(serverKey)
		if serverKey == "" {
			return midtransUnauthorized(c, "Server key is required")
		}

		m, err := validator.AuthenticateServerKey(c.UserContext(), serverKey)
		if err != nil {
			return midtransUnauthorized(c, "Access denied due to unauthorized transaction, please check client or server key")
		}

		c.Locals(MerchantLocalKey, m)
		return c.Next()
	}
}

func midtransUnauthorized(c *fiber.Ctx, message string) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"status_code":    "401",
		"status_message": message,
	})
}
