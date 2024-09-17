package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *Crowner) getPublicEvents(c *fiber.Ctx) error {
	var (
		req = dto.ListPublicEventRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::getPublicEvent -s - failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicEvent -s - failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	code, errs := req.CustomValidation()
	if errs != nil {
		log.Warn().Any("payload", req).Msg("handler::getPublicEvent -s - failed to validate request")
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.ListPublicEvents(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *Crowner) getPublicEvent(c *fiber.Ctx) error {
	var (
		req = dto.DetailPublicEventRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicEvent - failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.DetailPublicEvent(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *Crowner) getPublicCommunities(c *fiber.Ctx) error {
	var (
		req = dto.ListPublicCommunityRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::getPublicCommunities - failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicCommunities - failed to validate request")

		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	code, errs := req.CustomValidation()
	if errs != nil {
		log.Warn().Any("payload", req).Msg("handler::getPublicCommunities - failed to validate request")
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.ListPublicCommunities(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *Crowner) getPublicCommunity(c *fiber.Ctx) error {
	var (
		req = dto.DetailPublicCommunityRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicCommunity - failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.DetailPublicCommunity(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *Crowner) getPublicCommunityTutors(c *fiber.Ctx) error {
	var (
		req = dto.ListPublicCommunityTutorRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::getPublicCommunityTutors - failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicCommunityTutors - failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	code, errs := req.CustomValidation()
	if errs != nil {
		log.Warn().Any("payload", req).Msg("handler::getPublicCommunityTutors - failed to validate request")
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.ListPublicCommunityTutors(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *Crowner) getPublicCommunityTutor(c *fiber.Ctx) error {
	var (
		req = dto.DetailPublicCommunityTutorRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicCommunityTutor - failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.DetailPublicCommunityTutor(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *Crowner) globalSearch(c *fiber.Ctx) error {
	var (
		req = dto.GlobalSearchRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::searchCrowner - failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::searchCrowner - failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if code, errs := req.CustomValidation(); errs != nil {
		log.Warn().Any("payload", req).Msg("handler::searchCrowner - failed to validate request")
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GlobalSearch(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *Crowner) getPublicRelatedCrowners(c *fiber.Ctx) error {
	var (
		req = new(dto.RelatedCrownersRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::getPublicRelatedCrowners - failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicRelatedCrowners - failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.RelatedCrowners(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))

}
