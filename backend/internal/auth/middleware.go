package auth

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// AuthenticateAccess validates the access JWT from cookie or Authorization header.
func (s *Service) AuthenticateAccess(c *fiber.Ctx) (string, error) {
	token := c.Cookies(AccessCookieName)
	if token == "" {
		header := c.Get("Authorization")
		if strings.HasPrefix(header, "Bearer ") {
			token = strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		}
	}
	if token == "" {
		return "", ErrUnauthorized
	}
	userID, _, err := s.tokens.ParseAccess(token)
	return userID, err
}
