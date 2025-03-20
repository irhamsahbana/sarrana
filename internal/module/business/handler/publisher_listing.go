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

func (h *businessHandler) createListing(c *fiber.Ctx) error {
	var (
		req = new(entity.CreateListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::createCommListing - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		req.RemoveImage()
		log.Warn().Err(err).Any("payload", req.Log()).Msg("handler::createCommListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req.Log()).Msg("handler::createCommListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	anything, err := h.service.CreateListing(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	var msg string

	if req.IsDirect != nil && !*req.IsDirect {
		msg = "Your listing has been created, please wait for review"
	} else {
		msg = "Your listing has been created, please make a payment to publish it"
	}

	return c.JSON(response.Success(anything, msg))
}

func (h *businessHandler) getListings(c *fiber.Ctx) error {
	var (
		req = new(entity.GetListingsReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getListings - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	req.SetDefault()
	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getListings - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetListings(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) deleteListing(c *fiber.Ctx) error {
	var (
		req = new(entity.DeleteListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.Id = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::deleteListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.DeleteListing(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your listing has been deleted"))
}

func (h *businessHandler) updateListing(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateListing - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.Id = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateListing(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your listing has been updated, please wait for admin acceptance"))
}

func (h *businessHandler) calculateListing(c *fiber.Ctx) error {
	var (
		req = new(entity.CalculateListingReq)
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::calculateListing - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::calculateListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.CalculateListing(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) rePublishListing(c *fiber.Ctx) error {
	var (
		req = new(entity.RepublishListingReq)
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::rePublishListing - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.Id = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::rePublishListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.RepublishListing(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, "Your listing has been republished"))
}
