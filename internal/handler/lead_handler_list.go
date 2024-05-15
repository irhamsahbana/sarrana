package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *LeadHandler) LeadList(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		request          = &dto.LeadListRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.QueryParser(request); err != nil {
		log.Error().Err(err).Msg("handler::LeadHandler-LeadList - Error while parsing request")
		return c.Status(fiber.StatusBadRequest).
			JSON(response.Error(err))
	}

	request.SearchResult = c.Query("search_result", "all")
	request.SortBy = c.Query("sort_by", "created_at")
	request.SortType = c.Query("sort_type", "asc")
	searchKeyword := c.Query("search_keyword")
	if searchKeyword != "" {
		request.SearchKeyword = &searchKeyword
	}
	userName := c.Query("user_name")
	if userName != "" {
		request.UserName = &userName
	}
	userEmail := c.Query("user_email")
	if userEmail != "" {
		request.UserEmail = &userEmail
	}

	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::LeadHandler-LeadList - Error while validating request")
		code, errors := errmsg.Errors(err, request)
		return c.Status(code).JSON(response.Error(errors))
	}

	result, meta, err := h.service.LeadList(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::LeadHandler-LeadList - Error while finding leads")
		return c.Status(fiber.StatusInternalServerError).
			JSON(response.Error("Error while finding leads"))
	}

	data := map[string]interface{}{
		"items": result,
		"meta":  meta,
	}

	return c.Status(fiber.StatusOK).
		JSON(response.Success(data, ""))
}
