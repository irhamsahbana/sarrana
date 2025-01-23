package handler

import (
	"codebase-app/internal/adapter"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *businessHandler) getProfile(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		l   = m.GetLocals(c)
	)

	result, err := h.service.GetProfile(ctx, l.GetUserId())
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) updateProfile(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateProfileReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateProfile - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateProfile - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateProfile - Invalid request payload")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateProfile(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your profile has been updated"))
}
