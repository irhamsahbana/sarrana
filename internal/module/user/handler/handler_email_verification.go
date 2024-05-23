package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *User) verifyEmail(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.EmailVerificationRequest{}
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-verifyEmail Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-verifyEmail Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	_, err := h.service.VerifyEmail(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-verifyEmail Error while verifying email")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "Your token is invalid or expired, please request new email verification token."))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(nil, "Email verified successfully."))
}

func (h *User) resendEmailVerification(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.ResendEmailVerificationRequest{}
	)

	userId, ok := c.Locals("user_id").(string)
	if !ok {
		log.Warn().Msg("handler::userHandler-resendEmailVerification Error while fetching user")
		return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorsWithMessage(nil, "Unauthorized."))
	}

	req.UserId = userId

	err := h.service.ResendEmailVerification(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-resendEmailVerification Error while resending email verification")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "User not found."))
	}

	return c.JSON(response.Success(nil, ""))
}
