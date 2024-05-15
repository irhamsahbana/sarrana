package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *ProductInquiryHandler) AdminProductInquiryList(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		validatorAdapter = adapter.Adapters.Validator
		request          = &dto.AdminProductInquiryListRequest{}
		data             = make(map[string]interface{})
	)

	if err := c.QueryParser(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-AdminProductInquiryList unable to parse query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-AdminProductInquiryList unable to validate request")
		code, errs := errmsg.Errors(err, request)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	result, meta, err := h.service.AdminProductInquiryList(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-AdminProductInquiryList unable to get product inquiries")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	data["data"] = result
	data["meta"] = meta

	return c.Status(fiber.StatusOK).JSON(response.Success(data, ""))
}
