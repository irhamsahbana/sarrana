package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *User) forgotPassword(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.ForgotPasswordRequest{}
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-forgotPassword Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-forgotPassword Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.ForgotPassword(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-forgotPassword Error while sending forgot password email")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *User) validateResetPasswordToken(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.ValidateResetPasswordTokenRequest{}
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-validateResetPasswordToken Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-validateResetPasswordToken Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.ValidateResetPasswordToken(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-validateResetPasswordToken Error while validating reset password token")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "Your token is invalid or expired, please request new password reset token."))
	}

	return c.JSON(response.Success(nil, "Your token is valid."))
}

func (h *User) resetPassword(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.ResetPasswordRequest{}
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-resetPassword Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-resetPassword Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.ResetPassword(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-resetPassword Error while resetting password")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}
