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

func (h *businessHandler) getRegistries(c *fiber.Ctx) error {
	var (
		req = new(entity.GetAdminRegistriesReq)
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getRegistries - Failed to parse query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getRegistries - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.svcAdmin.GetRegistries(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) getRegistry(c *fiber.Ctx) error {
	var (
		req = new(entity.GetAdminRegistryReq)
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::GetRegistry - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.svcAdmin.GetRegistry(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) getPublicRegistry(c *fiber.Ctx) error {
	var (
		req = new(entity.GetPublicRegistryReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicRegistry - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.ServicePublic.GetRegistry(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) updateRegistryFile(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateRegistryFileReq)
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateRegistryFile - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		req.RemoveFile()
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateRegistryFile - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateRegistryFile(c.Context(), req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *businessHandler) getVerificationStatus(c *fiber.Ctx) error {
	var (
		l = m.GetLocals(c)
	)

	result, err := h.service.GetVerificationStatus(c.Context(), l.GetUserId())
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result.IsVerified, result.Msg))
}

func (h *businessHandler) rateBusiness(c *fiber.Ctx) error {
	var (
		req = new(entity.RateBusinessReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::rateBusiness - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.BusinessId = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::rateBusiness - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.RateBusiness(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your rating has been submitted"))
}

func (h *businessHandler) createRegistryDocsRequest(c *fiber.Ctx) error {
	var (
		req = new(entity.CreateAdminRegistryDocsRequest)
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::createRegistryDocsRequest - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.RegistryId = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::createRegistryDocsRequest - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.svcAdmin.CreateDocsRequest(c.Context(), req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your request has been submitted"))
}

func (h *businessHandler) deleteAdminRegistry(c *fiber.Ctx) error {
	var (
		req = new(entity.AdminDeleteRegistryReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::deleteAdminRegistry - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.svcAdmin.DeleteRegistry(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "The registry has been deleted"))
}
