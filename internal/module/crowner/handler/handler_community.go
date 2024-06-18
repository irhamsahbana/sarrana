package handler

import (
	"codebase-app/internal/adapter"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
	"github.com/valyala/fasthttp"
)

func (h *Crowner) createCommunity(c *fiber.Ctx) error {
	var (
		req    = dto.CreateCommunityRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-createCommunity failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	file, err := c.FormFile("image")
	if err != nil {
		if err != fasthttp.ErrMissingFile {
			log.Warn().Err(err).Msg("handler::Crowner-createCommunity failed to get image file from request")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
		}
	}

	req.UserId = l.GetUserId()
	req.Image = file
	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-createCommunity failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.CreateCommunity(ctx, &req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success(nil, "Your community has been created, please wait for admin acceptance"))
}

func (h *Crowner) listCommunities(OnlyOwnerOccupied bool) func(*fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		var (
			req    = dto.ListCommunityRequest{}
			ctx    = c.Context()
			v      = adapter.Adapters.Validator
			locals = m.Locals{}
			l      = locals.GetLocals(c)
		)

		if err := c.QueryParser(&req); err != nil {
			log.Warn().Err(err).Msg("handler::Crowner-listCommunities failed to parse query params")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
		}

		req.UserId = l.GetUserId()
		req.Role = l.GetRole()
		req.OnlyOwnerOccupied = OnlyOwnerOccupied
		req.SetDefaults()

		if err := v.Validate(&req); err != nil {
			log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-listCommunities failed to validate request")
			code, errs := errmsg.Errors(err, &req)
			return c.Status(code).JSON(response.Error(errs))
		}

		res, err := h.service.ListCommunities(ctx, &req)
		if err != nil {
			code, errs := errmsg.Errors[error](err)
			return c.Status(code).JSON(response.Error(errs))
		}

		return c.JSON(response.Success(res, ""))
	}
}

func (h *Crowner) getCommunity(c *fiber.Ctx) error {
	var (
		req    = dto.DetailCommunityRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.Id = c.Params("id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-getCommunity failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.DetailCommunity(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *Crowner) getCommunityFollowers(c *fiber.Ctx) error {
	var (
		req    = dto.ListCommunityFollowersRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-getCommunityFollowers failed to parse query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}
	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.Id = c.Params("id")
	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-getCommunityFollowers failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.ListCommunityFollowers(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *Crowner) updateCommunity(c *fiber.Ctx) error {
	var (
		req    = dto.UpdateCommunityRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-updateCommunity failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	file, err := c.FormFile("image")
	if err != nil {
		if err != fasthttp.ErrMissingFile {
			log.Warn().Err(err).Msg("handler::Crowner-updateCommunity failed to get image file from request")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
		}
	}

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.Id = c.Params("id")
	req.Image = file
	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-updateCommunity failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateCommunity(ctx, &req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your community has been updated, please wait for admin acceptance"))
}

func (h *Crowner) deleteCommunity(c *fiber.Ctx) error {
	var (
		req    = dto.DeleteCommunityRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	req.Id = c.Params("id")
	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-deleteCommunity failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.DeleteCommunity(ctx, &req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your community has been deleted"))
}
