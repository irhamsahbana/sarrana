package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *ProductHandler) GetProductSuggestions(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		request          = &dto.ProductSuggestionRequest{}
		res              = make([]*dto.ProductSuggestionResponse, 0)
		validatorAdapter = adapter.Adapters.Validator
		errs             = make(map[string][]string)
	)

	// bind request to struct
	if err := c.QueryParser(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-GetProductSuggestions - Error while binding request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	// validate request
	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-GetProductSuggestions - Error while validating request")
		code, errs := errmsg.Errors(err, request)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", res))
	}

	res, err := h.service.GetProductSuggestion(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-GetProductSuggestions - Error while getting product suggestions")
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorsWithMessage(errs, "", res))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(res, ""))
}
