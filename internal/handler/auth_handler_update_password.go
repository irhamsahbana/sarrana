package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *AuthHandler) UpdatePassword(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		request          = &dto.UpdatePasswordRequest{}
		validatorAdapter = adapter.Adapters.Validator
		userId           = c.Locals("user_id")
	)

	// convert userId to int64
	userIdInt64, ok := userId.(int64)
	if !ok {
		log.Error().Msg("handler::AuthHandler-UpdatePassword - Error while converting userId to int64")
		return c.Status(fiber.StatusUnauthorized).
			JSON(response.Error("Unauthorized"))
	}

	if err := c.BodyParser(request); err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-UpdatePassword - Error while parsing request body")
		return c.Status(fiber.StatusBadRequest).
			JSON(response.Error(err))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-UpdatePassword - Error while validating request")
		code, errs := errmsg.Errors(err, request)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdatePassword(ctx, userIdInt64, request); err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-UpdatePassword - Error while updating password")
		code, errs := errmsg.Errors[error](err, nil)
		if errs != nil {
			if _, ok := errs["current_password"]; ok {
				return c.Status(code).JSON(response.ErrorsWithMessage(errs, "Your credentials do not match!", nil))
			}
		}
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.Status(fiber.StatusOK).
		JSON(response.Success(nil, "Password has been updated successfully."))
}
