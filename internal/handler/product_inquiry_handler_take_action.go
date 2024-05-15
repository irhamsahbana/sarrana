package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *ProductInquiryHandler) AdminProductInquiryTakeAction(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		validatorAdapter = adapter.Adapters.Validator
		request          = &dto.AdminProductInquiryTakeActionRequest{Ulid: c.Params("ulid")}
	)

	if err := c.BodyParser(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-AdminProductInquiryTakeAction unable to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-AdminProductInquiryTakeAction unable to validate request")
		code, errs := errmsg.Errors(err, request)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	err := h.service.AdminProductInquiryTakeAction(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-AdminProductInquiryTakeAction unable to update product inquiry")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(nil, ""))
}
