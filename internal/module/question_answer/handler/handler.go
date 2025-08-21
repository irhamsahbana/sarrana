package handler

import (
	"codebase-app/internal/adapter"
	integMixBread "codebase-app/internal/integration/mixbread"
	integSafeGuard "codebase-app/internal/integration/service-safe-guard"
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

func NewQAHandler(
	safeGuard integSafeGuard.ServiceSafeGuard,
	mixBread integMixBread.ServiceMixBread,

) *qaHandler {
	repo := repository.NewQARepository(mixBread)
	service := service.NewQAService(repo, safeGuard)
	handler := &qaHandler{
		service: service,
	}

	return handler
}

func (h *qaHandler) Register(router fiber.Router) {
	discussions := router.Group("/discussions")

	discussions.Get("/", h.getQuestions)
	discussions.Post("/", m.AuthBearer, h.createQuestion)
	discussions.Get("/:question_id/answers", h.getQuestionAnswers)
	discussions.Post("/:question_id/answers",
		m.AuthBearer,
		m.AuthRole([]string{"client", "commercial", "business"}),
		h.createAnswer,
	)
	discussions.Delete("/:qa_id", m.AuthBearer, m.AuthRole([]string{"client", "commercial", "business"}), h.deleteQuestionAnswer)

	adminDiscussions := router.Group("/admin-management/discussions",
		m.AuthBearer,
		m.AuthRole([]string{"superadmin", "admin"}),
	)

	adminDiscussions.Get("/", h.getQuestionsAdmin)
	adminDiscussions.Get("/:question_id", h.getQuestionAdmin)
	adminDiscussions.Get("/:question_id/answers", h.getQuestionAnswersAdmin)
	adminDiscussions.Delete("/:qa_id", h.deleteQuestionAnswer)
}

func (h *qaHandler) getQuestions(c *fiber.Ctx) error {
	var (
		req = entity.GetQuestionsRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::getQuestions Failed to parse query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getQuestions Failed to validate request")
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
		log.Warn().Err(err).Msg("handler::getQuestionAnswers Failed to parse query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()
	req.QuestionId = c.Params("question_id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getQuestionAnswers Failed to validate request")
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
		req            = new(entity.CreateQuestionRequest)
		reqQnaAnalytic = new(entity.QnaAnalyticsReq)
		ctx            = c.Context()
		v              = adapter.Adapters.Validator
		l              = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::createQuestion Failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	reqQnaAnalytic.UserId = req.UserId
	reqQnaAnalytic.ListingId = req.EntityId

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::createQuestion Failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.CreateQuestion(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	errQnaAnalytics := h.service.QnaAnalytics(c.Context(), reqQnaAnalytic)
	if errQnaAnalytics != nil {
		log.Warn().Err(err).Msg("handler::createQuestion - unable to save qna analitic")
	}

	return c.JSON(response.Success(result, ""))
}

func (h *qaHandler) createAnswer(c *fiber.Ctx) error {
	var (
		req = entity.CreateAnswerRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::createAnswer Failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.QuestionId = c.Params("question_id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::createAnswer Failed to validate request")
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

func (h *qaHandler) getQuestionsAdmin(c *fiber.Ctx) error {
	var (
		req = entity.GetQuestionsAdminRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::getQuestionsAdmin Failed to parse query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getQuestionsAdmin Failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetQuestionsAdmin(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))

}

func (h *qaHandler) getQuestionAdmin(c *fiber.Ctx) error {
	var (
		req = entity.GetQuestionAdminRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.QuestionId = c.Params("question_id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getQuestionAdmin Failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetQuestionAdmin(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *qaHandler) getQuestionAnswersAdmin(c *fiber.Ctx) error {
	var (
		req = entity.GetQuestionAnswersAdminRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::getQuestionAnswersAdmin Failed to parse query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()
	req.QuestionId = c.Params("question_id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getQuestionAnswersAdmin Failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetQuestionAnswersAdmin(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *qaHandler) deleteQuestionAnswer(c *fiber.Ctx) error {
	var (
		req = entity.DeleteQuestionAnswerRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.Id = c.Params("qa_id")
	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::deleteQuestionAnswer Failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.DeleteQuestionAnswer(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Question/Answer deleted successfully"))

}
