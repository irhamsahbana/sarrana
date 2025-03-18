package handler

import (
	"codebase-app/internal/adapter"
	integMixBread "codebase-app/internal/integration/mixbread"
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

func NewMessageHandler(
	mixBread integMixBread.ServiceMixBread,
) *msgHandler {
	var handler = new(msgHandler)
	repo := repository.NewMessageRepository(mixBread)
	service := service.NewMessageService(repo)
	handler.service = service
	return handler
}

func (h *msgHandler) Register(router fiber.Router) {
	router.Post("direct-messages", middleware.AuthBearer, h.createDrirectChat)
	router.Get("/direct-messages", middleware.AuthBearer, h.GetDirectMessages)
	router.Get("/direct-messages/:id", middleware.AuthBearer, h.GetDirectMessageDetail)
	router.Get("direct-messages/:id/conversations", middleware.AuthBearer, h.getDirectConversations)
	router.Get("unread-direct-message-counters", middleware.AuthBearer, h.unreadDirectMessageCounters)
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
		req                = new(entity.CreateDirectMessageReq)
		reqMessageAnalytic = new(entity.MessageAnalyticsReq)
		v                  = adapter.Adapters.Validator
		l                  = middleware.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::createDrirectChat - invalid body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	reqMessageAnalytic.UserId = req.UserId
	reqMessageAnalytic.ListingId = req.ListingId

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

	errMessageAnalytics := h.service.MessageAnalytics(c.Context(), reqMessageAnalytic)
	if errMessageAnalytics != nil {
		log.Warn().Err(err).Msg("handler::createDrirectChat - unable to save message analitic")
	}

	return c.JSON(response.Success(resp, "Type a message and start a conversation"))
}

func (h *msgHandler) getDirectConversations(c *fiber.Ctx) error {
	var (
		req = new(entity.DirectConversationsReq)
		v   = adapter.Adapters.Validator
		l   = middleware.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::getDirectConversations - invalid query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.ConversationId = c.Params("id")
	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getDirectConversations - invalid request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	resp, err := h.service.GetDirectConversations(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(resp, ""))
}

func (h *msgHandler) unreadDirectMessageCounters(c *fiber.Ctx) error {
	var (
		req = new(entity.UnreadDirectMessageCountersReq)
		v   = adapter.Adapters.Validator
		l   = middleware.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::unreadDirectMessageCounters - invalid query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::unreadDirectMessageCounters - invalid request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	resp, err := h.service.UnreadDirectMessageCounters(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(resp.UnreadCount, ""))
}

func (h *msgHandler) GetDirectMessages(c *fiber.Ctx) error {
	var (
		req = new(entity.DirectMessagesReq)
		v   = adapter.Adapters.Validator
		l   = middleware.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::GetDirectMessages - invalid query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::GetDirectMessages - invalid request")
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

func (h *msgHandler) GetDirectMessageDetail(c *fiber.Ctx) error {
	var (
		req = new(entity.DirectMessageDetailReq)
		v   = adapter.Adapters.Validator
		l   = middleware.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::GetDirectMessageDetail - invalid query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.ConversationId = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::GetDirectMessageDetail - invalid request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	resp, err := h.service.GetDirectMessage(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(resp, ""))
}
