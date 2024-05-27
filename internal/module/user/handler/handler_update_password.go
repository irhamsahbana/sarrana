package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/middleware"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *User) updatePassword(c *fiber.Ctx) error {
	var (
		ctx    = c.Context()
		req    = &dto.UpdatePasswordRequest{}
		v      = adapter.Adapters.Validator
		locals = middleware.Locals{}
	)

	locals = locals.GetLocals(c)
	req.UserId = locals.UserId

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::userHandler-updatePassword Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::userHandler-updatePassword Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.UpdatePassword(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}
