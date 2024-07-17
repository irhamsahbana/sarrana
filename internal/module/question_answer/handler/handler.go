package handler

import (
	"codebase-app/internal/adapter"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/question_answer/entity"
	"codebase-app/internal/module/question_answer/ports"
	"codebase-app/internal/module/question_answer/repository"
	"codebase-app/internal/module/question_answer/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type qaHandler struct {
	service ports.QAService
}

func NewQAHandler() *qaHandler {
	repo := repository.NewQARepository()
	service := service.NewQAService(repo)
	handler := &qaHandler{
		service: service,
	}

	return handler
}

func (h *qaHandler) Register(router fiber.Router) {
	discussions := router.Group("/discussions")

	discussions.Get("/questions", h.getQuestions)
	discussions.Get("/questions/:question_id/answers", h.getQuestionAnswers)
	discussions.Post("/questions/:entity_id", m.AuthBearer, h.createQuestion)
	discussions.Post("/questions/:question_id/answers", m.AuthBearer, h.createAnswer)
}

func (h *qaHandler) getQuestions(c *fiber.Ctx) error {
	var (
		req = entity.GetQuestionsRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("Failed to parse query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("Failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetQuestions(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *qaHandler) getQuestionAnswers(c *fiber.Ctx) error {
	var (
		req = entity.GetQuestionAnswersRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("Failed to parse query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()
	req.QuestionId = c.Params("question_id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("Failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetQuestionAnswers(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *qaHandler) createQuestion(c *fiber.Ctx) error {
	var (
		req    = entity.CreateQuestionRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("Failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.EntityId = c.Params("entity_id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("Failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.CreateQuestion(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *qaHandler) createAnswer(c *fiber.Ctx) error {
	var (
		req    = entity.CreateAnswerRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("Failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.QuestionId = c.Params("question_id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("Failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.CreateAnswer(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}
