package handler

import (
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *AuthHandler) ResendEmailVerification(c *fiber.Ctx) error {
	userId := c.Locals("user_id")
	ctx := c.Context()

	// convert userId to int64
	userIdInt64, ok := userId.(int64)
	if !ok {
		log.Error().Msg("handler::AuthHandler-ResendEmailVerification - Error while converting userId to int64")
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Unauthorized"))
	}

	err := h.service.ResendEmailVerification(ctx, userIdInt64)
	if err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-ResendEmailVerification - Error while resending email verification")
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(nil, ""))
}
