package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *businessHandler) registerPersonal(c *fiber.Ctx) error {
	var (
		req = new(entity.RegisterPersonalReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::registerPersonal - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.RegisterPersonal(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your registration has been completed"))
}

func (h *businessHandler) registerCompany(c *fiber.Ctx) error {
	var (
		req = new(entity.RegisterCompanyReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::registerCompany - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::registerCompany - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::registerCompany - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.RegisterCompany(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your registration has been completed"))
}
