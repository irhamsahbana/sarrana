package handler

import (
	"codebase-app/internal/adapter"
	integdospace "codebase-app/internal/integration/digitaloceanspace"
	integfcm "codebase-app/internal/integration/fcm"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/internal/module/crowner/ports"
	"codebase-app/internal/module/crowner/repository"
	"codebase-app/internal/module/crowner/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type Crowner struct {
	service ports.CrownerService
}

func NewCrownerHandler(
	dospace integdospace.DigitaloceanSpaceContract,
	fcm integfcm.FCMContract,
) *Crowner {
	handler := &Crowner{}

	repo := repository.NewCrownerRepo()
	service := service.NewCrownerService(repo, dospace, fcm)

	handler.service = service

	return handler
}

func (h *Crowner) Register(router fiber.Router) {
	router.Get("/landing", h.getLanding)

	crowner := router.Group("/crowner")

	/* Public Endpoint START*/
	crowner.Get("/search", h.globalSearch)
	crowner.Get("/events", h.getPublicEvents)
	crowner.Get("/events/:id", h.getPublicEvent)

	crowner.Get("/communities", h.getPublicCommunities)
	crowner.Get("/communities/:id", h.getPublicCommunity)

	crowner.Get("/community-tutors", h.getPublicCommunityTutors)
	crowner.Get("/community-tutors/:id", h.getPublicCommunityTutor)

	crowner.Get("/related-crowners", h.getPublicRelatedCrowners)
	/* Public Endpoint END*/

	publisher := crowner.Group("/user-publisher", m.AuthBearer, m.AuthRole([]string{"client"}))
	subscriber := crowner.Group("/user-subscriber", m.AuthBearer, m.AuthRole([]string{"client"}))

	publisher.Post("/events", h.createEvent)
	publisher.Get("/events", h.listEvents(true))
	publisher.Get("/events/:id", h.getEvent)
	publisher.Get("/events/:id/rsvps", h.getEventRsvps)
	publisher.Get("/events/:id/interests", h.getEventInterests)
	publisher.Patch("/events/:id/visibility", h.updateVisibility("event"))
	publisher.Patch("/events/:id", h.updateEvent)
	publisher.Delete("/events/:id", h.deleteEvent)
	publisher.Get("/dashboard", h.dashboard)

	publisher.Post("/communities", h.createCommunity)
	publisher.Get("/communities", h.listCommunities(true))
	publisher.Get("/communities/:id", h.getCommunity)
	publisher.Get("/communities/:id/followers", h.getCommunityFollowers)
	publisher.Patch("/communities/:id/visibility", h.updateVisibility("community"))
	publisher.Patch("/communities/:id", h.updateCommunity)
	publisher.Delete("/communities/:id", h.deleteCommunity)

	publisher.Post("/community-tutors", h.createCommunityTutor)
	publisher.Get("/community-tutors", h.listCommunityTutors(true))
	publisher.Get("/community-tutors/:id", h.getCommunityTutor)
	publisher.Patch("/community-tutors/:id", h.updateCommunityTutor)
	publisher.Patch("/community-tutors/:id/visibility", h.updateVisibility("community-tutor"))
	publisher.Delete("/community-tutors/:id", h.deleteCommunityTutor)
	publisher.Get("/community-tutors/:id/interests", h.getCommunityTutorInterests)

	subscriber.Get("/interests", h.listInterests) // interest of all crowner
	subscriber.Post("/toggle-interests/:id", h.toggleInterest)
	subscriber.Post("/events/:id/rsvps", h.toggleEventRsvp)
	subscriber.Get("/reserved-events", h.listReservedEvents)

	h.registerAdmin(crowner)
}

func (h *Crowner) listInterests(c *fiber.Ctx) error {
	var (
		req = dto.ListInterestRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.UserId = l.GetUserId()

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-listInterests failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-listInterests failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.ListInterests(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

// kind = event | community
func (h *Crowner) updateVisibility(kind string) func(c *fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		var (
			req = dto.UpdateVisibilityRequest{}
			ctx = c.Context()
			v   = adapter.Adapters.Validator
			l   = m.GetLocals(c)
			msg string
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
		} else if kind == "community" {
			msg = "Your community has been updated"
		} else if kind == "community-tutor" {
			msg = "Your community tutor has been updated"
		} else {
			msg = "Your data has been updated"
		}

		return c.JSON(response.Success(nil, msg))
	}
}

func (h *Crowner) dashboard(c *fiber.Ctx) error {
	var (
		req = dto.DashboardRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.UserId = l.GetUserId()

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-Dashboard failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-Dashboard failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.Dashboard(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *Crowner) toggleInterest(c *fiber.Ctx) error {
	var (
		req = dto.ToggleInterestRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.UserId = l.GetUserId()
	req.Id = c.Params("id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-toggleInterest failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	isInterested, err := h.service.ToggleInterest(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	msg := "Interest has been saved"
	if !isInterested {
		msg = "Interest has been removed"
	}

	return c.JSON(response.Success(nil, msg))
}

func (h *Crowner) toggleEventRsvp(c *fiber.Ctx) error {
	var (
		req = dto.ToggleEventRsvpRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.UserId = l.GetUserId()
	req.Id = c.Params("id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-toggleEventRsvp failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	isRsvp, err := h.service.ToggleEventRsvp(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	msg := "Reservation has been saved"
	if !isRsvp {
		msg = "Reservation has been removed"
	}

	return c.JSON(response.Success(nil, msg))
}

func (h *Crowner) listReservedEvents(c *fiber.Ctx) error {
	var (
		req = dto.ListReservedEventRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.UserId = l.GetUserId()

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-listReservedEvents failed to parse request query")
		return c.JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-listReservedEvents failed to validate request")
		return c.JSON(response.Error(err))
	}

	resp, err := h.service.ListReservedEvents(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(resp, ""))
}

func (h *Crowner) getLanding(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	resp, err := h.service.GetLanding(ctx)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(resp, ""))
}
