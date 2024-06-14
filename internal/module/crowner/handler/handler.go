package handler

import (
	"codebase-app/internal/adapter"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/internal/module/crowner/ports"
	"codebase-app/internal/module/crowner/repository"
	"codebase-app/internal/module/crowner/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
	"github.com/valyala/fasthttp"
)

type Crowner struct {
	service ports.CrownerService
}

func NewCrownerHandler() *Crowner {
	handler := &Crowner{}

	repo := repository.NewCrownerRepo()
	service := service.NewCrownerService(repo)

	handler.service = service

	return handler
}

func (h *Crowner) Register(router fiber.Router) {
	crowner := router.Group("/crowner")
	publisher := crowner.Group("/user-publisher")

	publisher.Post("/events",
		m.AuthBearer,
		m.AuthRole([]string{"client"}),
		h.createEvent,
	)
	publisher.Get("/events", m.AuthBearer, h.listEvents)
	publisher.Get("/events/:id", m.AuthBearer, h.getEvent)
	publisher.Get("/events/:id/rsvps", m.AuthBearer, h.getEventRsvps)
	publisher.Get("/events/:id/interests", m.AuthBearer, h.getEventInterests)
	publisher.Patch("/events/:id/visibility", m.AuthBearer, h.updateVisibility("event"))
	publisher.Patch("/events/:id", m.AuthBearer, h.updateEvent)
	publisher.Delete("/events/:id", m.AuthBearer, h.deleteEvent)

	publisher.Post("/communities", m.AuthBearer, h.createCommunity)
	publisher.Get("/communities", m.AuthBearer, h.listCommunities)
	publisher.Get("/communities/:id", m.AuthBearer, h.getCommunity)
	publisher.Get("/communities/:id/followers", m.AuthBearer, h.getCommunityFollowers)
	publisher.Patch("/communities/:id/visibility", m.AuthBearer, h.updateVisibility("community"))
	publisher.Patch("/communities/:id", m.AuthBearer, h.updateCommunity)
	publisher.Delete("/communities/:id", m.AuthBearer, h.deleteCommunity)

	h.registerAdmin(crowner)
}

func (h *Crowner) createEvent(c *fiber.Ctx) error {
	var (
		req    = dto.CreateEventRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
	)

	l := locals.GetLocals(c)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-createEvent failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	file, err := c.FormFile("image")
	if err != nil {
		if err != fasthttp.ErrMissingFile {
			log.Warn().Err(err).Msg("handler::Crowner-createEvent failed to get image file from request")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
		}
	}

	req.SetDefaults()
	req.UserId = l.GetUserId()
	req.Image = file

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-createEvent failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.CreateEvent(ctx, &req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success(nil, "Your event has been created, please wait for admin acceptance"))
}

func (h *Crowner) listEvents(c *fiber.Ctx) error {
	var (
		req    = dto.ListEventRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-listEvents failed to parse query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-listEvents failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if code, errs := req.CustomValidation(); errs != nil {
		log.Warn().Any("payload", req).Msg("handler::Crowner-listEvents failed custom validation")
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.ListEvents(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *Crowner) getEvent(c *fiber.Ctx) error {
	var (
		req    = dto.DetailEventRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.EventId = c.Params("id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-getEvent failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.DetailEvent(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *Crowner) getEventInterests(c *fiber.Ctx) error {
	var (
		req    = dto.ListEventInterestRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.EventId = c.Params("id")

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-getEventInterests failed to parse query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-getEventInterests failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.ListEventInterests(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *Crowner) getEventRsvps(c *fiber.Ctx) error {
	var (
		req    = dto.ListEventRsvpsRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.EventId = c.Params("id")

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-getEventRsvps failed to parse query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-getEventRsvps failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.ListEventRsvps(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *Crowner) updateEvent(c *fiber.Ctx) error {
	var (
		req    = dto.UpdateEventRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-updateEvent failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	file, err := c.FormFile("image")
	if err != nil {
		if err != fasthttp.ErrMissingFile {
			log.Warn().Err(err).Msg("handler::Crowner-createEvent failed to get image file from request")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
		}
	}

	req.Image = file
	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.EventId = c.Params("id")
	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-updateEvent failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateEvent(ctx, &req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your event has been updated, please wait for admin acceptance"))
}

// kind = event | community
func (h *Crowner) updateVisibility(kind string) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		var (
			req    = dto.UpdateVisibilityRequest{}
			ctx    = c.Context()
			v      = adapter.Adapters.Validator
			locals = m.Locals{}
			l      = locals.GetLocals(c)
			msg    string
		)

		req.UserId = l.GetUserId()
		req.Role = l.GetRole()
		req.EventId = c.Params("id")

		if err := c.BodyParser(&req); err != nil {
			log.Warn().Err(err).Msg("handler::Crowner-updateVisibility failed to parse request body")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
		}

		if err := v.Validate(&req); err != nil {
			log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-updateVisibility failed to validate request")
			code, errs := errmsg.Errors(err, &req)
			return c.Status(code).JSON(response.Error(errs))
		}

		if err := h.service.UpdateVisibility(ctx, &req); err != nil {
			code, errs := errmsg.Errors[error](err)
			return c.Status(code).JSON(response.Error(errs))
		}

		if kind == "event" {
			msg = "Your event has been updated"
		} else {
			msg = "Your community has been updated"
		}

		return c.JSON(response.Success(nil, msg))
	}
}

func (h *Crowner) deleteEvent(c *fiber.Ctx) error {
	var (
		req    = dto.DeleteEventRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	req.EventId = c.Params("id")
	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-deleteEvent failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.DeleteEvent(ctx, &req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your event has been deleted"))
}
