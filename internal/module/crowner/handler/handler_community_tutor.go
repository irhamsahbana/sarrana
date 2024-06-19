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

func (h *Crowner) createCommunityTutor(c *fiber.Ctx) error {
	var (
		req    = dto.CreateCommunityTutorRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-createCommunityTutor failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	file, err := c.FormFile("image")
	if err != nil {
		if err != fasthttp.ErrMissingFile {
			log.Warn().Err(err).Msg("handler::Crowner-createCommunityTutor failed to get image file from request")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
		}
	}

	req.UserId = l.GetUserId()
	req.Image = file
	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-createCommunityTutor failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.CreateCommunityTutor(ctx, &req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your community tutor has been created, please wait for admin acceptance"))
}

func (h *Crowner) listCommunityTutors(OnlyOwnerOccupied bool) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		var (
			req    = dto.ListCommunityTutorRequest{}
			ctx    = c.Context()
			v      = adapter.Adapters.Validator
			locals = m.Locals{}
			l      = locals.GetLocals(c)
		)

		if err := c.QueryParser(&req); err != nil {
			log.Warn().Err(err).Msg("handler::Crowner-listCommunityTutors failed to parse request query")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
		}

		req.UserId = l.GetUserId()
		req.Role = l.GetRole()
		req.OnlyOwnerOccupied = OnlyOwnerOccupied
		req.SetDefaults()

		if err := v.Validate(&req); err != nil {
			log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-listCommunityTutors failed to validate request")
			code, errs := errmsg.Errors(err, &req)
			return c.Status(code).JSON(response.Error(errs))
		}

		data, err := h.service.ListCommunityTutors(ctx, &req)
		if err != nil {
			code, errs := errmsg.Errors[error](err)
			return c.Status(code).JSON(response.Error(errs))
		}

		return c.JSON(response.Success(data, ""))
	}
}

func (h *Crowner) getCommunityTutor(c *fiber.Ctx) error {
	var (
		req    = dto.DetailCommunityTutorRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.Id = c.Params("id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-getCommunityTutor failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	data, err := h.service.DetailCommunityTutor(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(data, ""))
}

func (h *Crowner) updateCommunityTutor(c *fiber.Ctx) error {
	var (
		req    = dto.UpdateCommunityTutorRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-updateCommunityTutor failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	file, err := c.FormFile("image")
	if err != nil {
		if err != fasthttp.ErrMissingFile {
			log.Warn().Err(err).Msg("handler::Crowner-updateCommunityTutor failed to get image file from request")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
		}
	}

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.Id = c.Params("id")
	req.Image = file
	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-updateCommunityTutor failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateCommunityTutor(ctx, &req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your community tutor has been updated, please wait for admin acceptance"))
}

func (h *Crowner) deleteCommunityTutor(c *fiber.Ctx) error {
	var (
		req    = dto.DeleteCommunityTutorRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	req.Id = c.Params("id")
	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-deleteCommunityTutor failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.DeleteCommunityTutor(ctx, &req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your community tutor has been deleted"))
}

func (h *Crowner) getCommunityTutorInterests(c *fiber.Ctx) error {
	var (
		req   = dto.ListCommunityTutorInterestsRequest{}
		ctx   = c.Context()
		v     = adapter.Adapters.Validator
		local = m.Locals{}
		l     = local.GetLocals(c)
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-getCommunityTutorInterests failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.Id = c.Params("id")
	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-getCommunityTutorInterests failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	data, err := h.service.ListCommunityTutorInterests(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(data, ""))
}
