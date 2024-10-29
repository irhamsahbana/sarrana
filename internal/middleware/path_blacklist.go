package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

func RefuseUrl(c *fiber.Ctx) error {
	if !strings.Contains(c.Path(), "/api/") {
		return c.SendStatus(fiber.StatusForbidden)
	}

	return c.Next()
}
