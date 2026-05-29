package api

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/stackos/stackos/backend/internal/auth"
)

func applySessionCookies(c *fiber.Ctx, pair auth.TokenPair, secure bool) {
	c.Cookie(&fiber.Cookie{
		Name:     auth.AccessCookieName,
		Value:    pair.AccessToken,
		Path:     "/",
		HTTPOnly: true,
		SameSite: "Lax",
		Secure:   secure,
		Expires:  pair.AccessExpires,
	})
	c.Cookie(&fiber.Cookie{
		Name:     auth.RefreshCookieName,
		Value:    pair.RefreshCookieValue(),
		Path:     "/api/v1/auth",
		HTTPOnly: true,
		SameSite: "Lax",
		Secure:   secure,
		Expires:  pair.RefreshExpires,
	})
}

func clearSessionCookies(c *fiber.Ctx, secure bool) {
	expired := time.Unix(0, 0)
	for _, spec := range []struct {
		name string
		path string
	}{
		{auth.AccessCookieName, "/"},
		{auth.RefreshCookieName, "/api/v1/auth"},
	} {
		c.Cookie(&fiber.Cookie{
			Name:     spec.name,
			Value:    "",
			Path:     spec.path,
			HTTPOnly: true,
			MaxAge:   -1,
			Expires:  expired,
			Secure:   secure,
		})
	}
}
