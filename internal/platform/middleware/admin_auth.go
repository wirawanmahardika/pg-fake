package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

const SessionCookieName = "pg_fake_session"

// CreateSessionToken signs username + expiry timestamp with HMAC-SHA256.
func CreateSessionToken(username, secret string, ttl time.Duration) string {
	exp := time.Now().Add(ttl).Unix()
	payload := fmt.Sprintf("%s|%d", username, exp)
	sig := signPayload(payload, secret)
	return payload + "|" + sig
}

// VerifySessionToken validates the HMAC signature and expiration timestamp.
func VerifySessionToken(token, secret string) (string, bool) {
	parts := strings.Split(token, "|")
	if len(parts) != 3 {
		return "", false
	}
	username, expStr, sig := parts[0], parts[1], parts[2]
	payload := username + "|" + expStr
	expectedSig := signPayload(payload, secret)
	if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
		return "", false
	}

	expUnix, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().Unix() > expUnix {
		return "", false
	}
	return username, true
}

func signPayload(payload, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// RequireAdminSession protects /admin/* routes using the signed HttpOnly session cookie.
func RequireAdminSession(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := c.Cookies(SessionCookieName)
		if token == "" {
			return redirectToLogin(c)
		}

		username, ok := VerifySessionToken(token, secret)
		if !ok {
			return redirectToLogin(c)
		}

		c.Locals("admin_user", username)
		return c.Next()
	}
}

func redirectToLogin(c *fiber.Ctx) error {
	if c.Get("HX-Request") == "true" {
		c.Set("HX-Redirect", "/admin/login")
		return c.SendStatus(fiber.StatusUnauthorized)
	}
	return c.Redirect("/admin/login")
}
