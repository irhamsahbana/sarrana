package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func AuthRole(authorizedRoles []string) func(*fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		forbiddenResponse := fiber.Map{
			"message": "Forbidden",
			"success": false,
		}

		role, ok := c.Locals("role").(string)
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(forbiddenResponse)
		}

		for _, authorizedRole := range authorizedRoles {
			if role == authorizedRole {
				return c.Next()
			}
		}

		log.Warn().Str("role", role).Any("authorized_roles", authorizedRoles).Msg("middleware::AuthRole - Unauthorized")
		return c.Status(fiber.StatusForbidden).JSON(forbiddenResponse)
	}
}
