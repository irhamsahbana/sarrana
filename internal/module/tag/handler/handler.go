package handler

import (
	"codebase-app/internal/module/tag/ports"
	"codebase-app/internal/module/tag/repository"
	"codebase-app/internal/module/tag/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type Tag struct {
	service ports.TagService
}

func NewTagHandler() *Tag {
	handler := &Tag{}

	repo := repository.NewTagRepo()
	service := service.NewTagService(repo)

	handler.service = service

	return handler
}

func (h *Tag) Register(router fiber.Router) {
	router.Get("/tags", h.TagList)
}

func (h *Tag) TagList(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	data, err := h.service.TagList(ctx)
	if err != nil {
		log.Error().Err(err).Msg("handler::tagHandler-TagList Error while getting tag list")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(data, ""))
}
