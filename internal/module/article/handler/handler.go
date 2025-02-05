package handler

import (
	"codebase-app/internal/adapter"
	integMixBread "codebase-app/internal/integration/mixbread"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/article/entity"
	"codebase-app/internal/module/article/ports"
	"codebase-app/internal/module/article/repository"
	"codebase-app/internal/module/article/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type articleHandler struct {
	service  ports.ArticleService
	mixBread integMixBread.ServiceMixBread
}

func NewArticleHandler(mixBread integMixBread.ServiceMixBread) *articleHandler {
	var (
		handler = new(articleHandler)
		repo    = repository.NewArticleRepository()
		service = service.NewArticleService(repo, mixBread)
	)

	handler.service = service
	return handler
}

func (h *articleHandler) Register(router fiber.Router) {
	router.Post("/admin/articles", m.AuthBearer, m.AuthRole([]string{"superadmin"}), h.createArticle)
	router.Patch("/admin/articles/:id", m.AuthBearer, m.AuthRole([]string{"superadmin"}), h.updateArticle)
	router.Delete("/admin/articles/:id", m.AuthBearer, m.AuthRole([]string{"superadmin"}), h.deleteArticle)
	router.Get("/articles", h.getArticles)
	router.Get("/article-categories", h.getArticleCategories)
	router.Get("/articles/:id", h.getArticle)
}

func (h *articleHandler) getArticleCategories(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	res, err := h.service.GetArticleCategories(ctx)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *articleHandler) createArticle(c *fiber.Ctx) error {
	var (
		req = new(entity.CreateArticleRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::createArticle - Failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		req.RemoveImage()
		log.Warn().Err(err).Any("payload", req).Msg("handler::createArticle - Invalid input")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::createArticle - Invalid input")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.CreateArticle(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *articleHandler) updateArticle(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateArticleRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::updateArticle - Failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		req.RemoveImage()
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateArticle - Invalid input")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateArticle - Invalid input")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.UpdateArticle(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *articleHandler) deleteArticle(c *fiber.Ctx) error {
	var (
		req = new(entity.DeleteArticleRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.Id = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::deleteArticle - Invalid input")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.DeleteArticle(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *articleHandler) getArticles(c *fiber.Ctx) error {
	var (
		req = new(entity.GetArticlesRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::getArticles - Failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getArticles - Invalid input")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.GetArticles(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *articleHandler) getArticle(c *fiber.Ctx) error {
	var (
		req = new(entity.ArticleByIdRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getArticle - Invalid input")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.GetArticle(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}
