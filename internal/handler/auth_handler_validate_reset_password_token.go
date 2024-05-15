package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *AuthHandler) ValidateResetPasswordToken(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		request          = &dto.ValidateResetPasswordTokenRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.BodyParser(request); err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-ValidateResetPasswordToken - Error while parsing request body")
		return c.Status(fiber.StatusBadRequest).
			JSON(response.Error(err))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-ValidateResetPasswordToken - Error while validating request")
		code, errors := errmsg.Errors(err, request)
		return c.Status(code).JSON(response.Error(errors))
	}

	if err := h.service.ValidatePasswordResetToken(ctx, request.Token); err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-ValidateResetPasswordToken - Error while validating reset password token")
		errors := make(map[string][]string)
		errors["token"] = []string{"Reset password token is invalid or expired."}
		return c.Status(fiber.StatusBadRequest).
			JSON(response.ErrorsWithMessage(errors, "The given token is invalid. Please check your token or resend to your email.", nil))
	}

	return c.Status(fiber.StatusOK).
		JSON(response.Success(nil, "Reset password token is valid"))
}
