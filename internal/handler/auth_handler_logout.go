package handler

import (
	"codebase-app/internal/infrastructure"
	"codebase-app/pkg/response"
	"time"

	"github.com/gofiber/fiber/v2"
)

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var (
		env    = infrastructure.Envs.App.Environtment
		secure = env == "production"
	)

	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    "",
		Expires:  time.Now().UTC().Add(-time.Hour),
		HTTPOnly: true,
		Secure:   secure,
	})

	return c.Status(fiber.StatusOK).JSON(response.Success(nil, ""))
}
