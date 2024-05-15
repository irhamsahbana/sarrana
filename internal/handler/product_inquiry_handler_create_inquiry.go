package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *ProductInquiryHandler) CreateProductInquiry(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		request          = &dto.ProductInquiryRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	userId, ok := c.Locals("user_id").(int64)
	if !ok {
		log.Error().Msg("handler::ProductInquiryHandler-CreateProductInquiry unable to get user_id from context")
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized"))
	}
	request.UserId = userId

	if err := c.BodyParser(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-CreateProductInquiry unable to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-CreateProductInquiry unable to validate request")
		code, errs := errmsg.Errors(err, request)
		return c.Status(code).
			JSON(response.Error(errs))
	}

	result, err := h.service.CreateProductInquiry(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-CreateProductInquiry unable to create product inquiry")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success(result, ""))
}

func (h *ProductInquiryHandler) CreateRFQ(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		request          = &dto.RFQrequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.BodyParser(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-CreateRFQ unable to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-CreateRFQ unable to validate request")
		code, errs := errmsg.Errors(err, request)
		return c.Status(code).
			JSON(response.Error(errs))
	}

	result, err := h.service.CreateRFQ(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-CreateRFQ unable to create RFQ")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success(result, ""))
}
