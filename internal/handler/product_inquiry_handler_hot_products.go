package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *ProductInquiryHandler) GetHotProducts(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		request          = &dto.HotProductInquiryRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.QueryParser(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-GetHotProducts unable to parse query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-GetHotProducts unable to validate request")
		code, errs := errmsg.Errors(err, request)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	result, err := h.service.GetHotProducts(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-GetHotProducts unable to get hot products")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(result, ""))
}
