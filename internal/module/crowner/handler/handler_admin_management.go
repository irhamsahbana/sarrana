package handler

import (
	"codebase-app/internal/adapter"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *Crowner) registerAdmin(crowner fiber.Router) {
	admin := crowner.Group(
		"/admin-management",
		m.AuthBearer,
		m.AuthRole([]string{"superadmin", "admin"}),
	)

	admin.Get("/events", h.listEvents(false))
	admin.Get("/events/:id", h.getEvent)
	admin.Get("/events/:id/rsvps", h.getEventRsvps)
	admin.Get("/events/:id/interests", h.getEventInterests)
	admin.Patch("/events/:id/visibility", h.updateVisibility("event"))
	admin.Patch("/events/:id", h.updateEvent)
	admin.Delete("/events/:id", h.deleteEvent)

	admin.Get("/communities", h.listCommunities(false))
	admin.Get("/communities/:id", h.getCommunity)
	admin.Get("/communities/:id/followers", h.getCommunityFollowers)
	admin.Patch("/communities/:id/visibility", h.updateVisibility("community"))
	admin.Patch("/communities/:id", h.updateCommunity)
	admin.Delete("/communities/:id", h.deleteCommunity)

	admin.Get("/community-tutors", h.listCommunityTutors(false))
	admin.Get("/community-tutors/:id", h.getCommunityTutor)
	admin.Patch("/community-tutors/:id", h.updateCommunityTutor)
	admin.Patch("/community-tutors/:id/visibility", h.updateVisibility("community-tutor"))
	admin.Delete("/community-tutors/:id", h.deleteCommunityTutor)
	admin.Get("/community-tutors/:id/interests", h.getCommunityTutorInterests)

	// acceptance status
	admin.Patch("/events/:id/acceptance-status", h.updateAcceptanceStatus)
	admin.Patch("/communities/:id/acceptance-status", h.updateAcceptanceStatus)
	admin.Patch("/community-tutors/:id/acceptance-status", h.updateAcceptanceStatus)
}

func (h *Crowner) updateAcceptanceStatus(c *fiber.Ctx) error {
	var (
		req    = dto.UpdateAcceptanceStatusRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::Crowner-updateAcceptanceStatus failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.CrownerId = c.Params("id")
	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::Crowner-updateAcceptanceStatus failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateAcceptanceStatus(ctx, &req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Acceptance status has been updated"))
}
