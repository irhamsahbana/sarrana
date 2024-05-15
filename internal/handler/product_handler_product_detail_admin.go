package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *ProductHandler) AdminProductDetail(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.AdminProductDetailRequest{Ulid: c.Params("ulid")}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := validatorAdapter.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminProductDetail - Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	product, err := h.service.AdminProductDetail(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminProductDetail - Error while getting product detail")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(product, ""))
}
