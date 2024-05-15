package handler

import (
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *AuthHandler) UserDetail(c *fiber.Ctx) error {
	var (
		ctx    = c.Context()
		userId = c.Locals("user_id")
	)

	// convert userId to int64
	userIdInt64, ok := userId.(int64)
	if !ok {
		log.Error().Msg("handler::AuthHandler-UserDetail - Error while converting userId to int64")
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Unauthorized"))
	}

	data, err := h.service.UserDetail(ctx, userIdInt64)
	if err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-UserDetail - Error while getting user detail")
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Unauthorized"))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(data, ""))
}
