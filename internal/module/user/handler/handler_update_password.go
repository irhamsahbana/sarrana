package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *User) updatePassword(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.UpdatePasswordRequest{}
		v   = adapter.Adapters.Validator
	)

	userId, ok := c.Locals("user_id").(string)
	if !ok {
		log.Warn().Msg("handler::userHandler-updatePassword Error while fetching user")
		return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorsWithMessage(nil, "Unauthorized."))
	}

	req.UserId = userId

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-updatePassword Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-updatePassword Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.UpdatePassword(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-updatePassword Error while updating password")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}
