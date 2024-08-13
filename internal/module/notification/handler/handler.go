package handler

import (
	"codebase-app/internal/adapter"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/notification/entity"
	"codebase-app/internal/module/notification/ports"
	"codebase-app/internal/module/notification/repository"
	"codebase-app/internal/module/notification/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type notifHandler struct {
	service ports.NotificationService
}

func NewNotifHandler() *notifHandler {
	handler := new(notifHandler)

	repo := repository.NewNotifRepository()
	service := service.NewNotifService(repo)

	handler.service = service

	return handler
}

func (h *notifHandler) Register(router fiber.Router) {
	notif := router.Group("/notifications", m.AuthBearer)

	notif.Get("/", h.getNotifications)
	notif.Post("/fcm-tokens", h.addFCMToken)
	notif.Patch("/mark-all-as-read", h.markAllAsRead)
	notif.Get("/unread-counters", h.unreadNotifCounter)
}

func (h *notifHandler) getNotifications(c *fiber.Ctx) error {
	var (
		req    = new(entity.GetNotificationsRequest)
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::GetNotifications failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.SetDefaults()

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("handler::GetNotifications failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(errs)
	}

	result, err := h.service.GetNotifications(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(errs)
	}

	return c.JSON(response.Success(result, ""))
}

func (h *notifHandler) markAllAsRead(c *fiber.Ctx) error {
	var (
		req    = new(entity.MarkAllAsReadRequest)
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("handler::MarkAllAsRead failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(errs)
	}

	if err := h.service.MarkAllAsRead(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(errs)
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *notifHandler) unreadNotifCounter(c *fiber.Ctx) error {
	var (
		ctx    = c.Context()
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	count, err := h.service.UnreadNotifCounter(ctx, l.GetUserId())
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(errs)
	}

	return c.JSON(response.Success(count, ""))
}

func (h *notifHandler) addFCMToken(c *fiber.Ctx) error {
	var (
		req   = new(entity.AddFCMTokenRequest)
		ctx   = c.Context()
		v     = adapter.Adapters.Validator
		local = m.Locals{}
		l     = local.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::AddFCMToken failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("handler::AddFCMToken failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(errs)
	}

	if err := h.service.AddFCMToken(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(errs)
	}

	return c.JSON(response.Success(nil, ""))
}
