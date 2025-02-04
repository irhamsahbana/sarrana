package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/middleware"
	"codebase-app/internal/module/message/entity"
	"codebase-app/internal/module/message/ports"
	"codebase-app/internal/module/message/repository"
	"codebase-app/internal/module/message/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type msgHandler struct {
	service ports.MessageService
}

func NewMessageHandler() *msgHandler {
	var handler = new(msgHandler)
	repo := repository.NewMessageRepository()
	service := service.NewMessageService(repo)
	handler.service = service
	return handler
}

func (h *msgHandler) Register(router fiber.Router) {
	router.Post("direct-messages", middleware.AuthBearer, h.createDrirectChat)
	router.Get("direct-messages/:conversation_id", middleware.AuthBearer, h.getDirectMessages)
	router.Get("/group-chats/:crowner_id", middleware.AuthBearer, h.GetMessages)
}

func (h *msgHandler) GetMessages(c *fiber.Ctx) error {
	var (
		req = new(entity.MessagesRequest)
		v   = adapter.Adapters.Validator
		l   = middleware.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::GetMessages - invalid query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.CrownerId = c.Params("crowner_id")
	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::GetMessages - invalid request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	resp, err := h.service.GetMessages(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(resp, ""))
}

func (h *msgHandler) createDrirectChat(c *fiber.Ctx) error {
	var (
		req = new(entity.CreateDirectMessageReq)
		v   = adapter.Adapters.Validator
		l   = middleware.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::createDrirectChat - invalid body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::createDrirectChat - invalid request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	resp, err := h.service.CreateDirectMessage(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(resp, ""))
}

func (h *msgHandler) getDirectMessages(c *fiber.Ctx) error {
	var (
		req = new(entity.DirectMessagesReq)
		v   = adapter.Adapters.Validator
		l   = middleware.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::getDirectMessages - invalid query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.ConversationId = c.Params("conversation_id")
	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getDirectMessages - invalid request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	resp, err := h.service.GetDirectMessages(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(resp, ""))
}
