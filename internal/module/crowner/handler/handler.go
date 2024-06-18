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

	publisher.Post("/community-tutors", m.AuthBearer, h.createCommunityTutor)
	publisher.Get("/community-tutors", m.AuthBearer, h.listCommunityTutors)
	publisher.Get("/community-tutors/:id", m.AuthBearer, h.getCommunityTutor)
	publisher.Patch("/community-tutors/:id", m.AuthBearer, h.updateCommunityTutor)
	publisher.Delete("/community-tutors/:id", m.AuthBearer, h.deleteCommunityTutor)
	publisher.Get("/community-tutors/:id/interests", m.AuthBearer, h.getCommunityTutorInterests)

	h.registerAdmin(crowner)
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

func (h *Crowner) createCommunityTutor(c *fiber.Ctx) error {
	return nil
}

func (h *Crowner) listCommunityTutors(c *fiber.Ctx) error {
	return nil
}

func (h *Crowner) getCommunityTutor(c *fiber.Ctx) error {
	return nil
}

func (h *Crowner) updateCommunityTutor(c *fiber.Ctx) error {
	return nil
}

func (h *Crowner) deleteCommunityTutor(c *fiber.Ctx) error {
	return nil
}

func (h *Crowner) getCommunityTutorInterests(c *fiber.Ctx) error {
	return nil
}
