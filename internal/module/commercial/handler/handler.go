package handler

import (
	"codebase-app/internal/adapter"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"codebase-app/internal/module/commercial/repository"
	"codebase-app/internal/module/commercial/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type commercialHandler struct {
	service ports.CommercialService
}

func NewCommercialHandler() *commercialHandler {
	var (
		repo    = repository.NewCommercialRepository()
		service = service.NewCommercialService(repo)
		handler = new(commercialHandler)
	)
	handler.service = service

	return handler
}

func (h *commercialHandler) Register(router fiber.Router) {
	router.Post("/auth/register", h.registerCommercial)
	router.Get("/services", h.getCommercialServices)
	router.Get("/profile", m.AuthBearer, h.getCommercialProfile)
}

func (h *commercialHandler) registerCommercial(c *fiber.Ctx) error {
	var (
		req = new(entity.RegisterCommercialReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::registerCommercial - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.RegisterCommercial(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your registration has been completed"))
}

func (h *commercialHandler) getCommercialServices(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	result, err := h.service.GetCommercialServices(ctx)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) getCommercialProfile(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		l   = m.GetLocals(c)
	)

	result, err := h.service.GetCommercialProfile(ctx, l.GetUserId())
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}
