package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *ProductHandler) GetAllProductList(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		request          = &dto.ProductListRequest{}
		validatorAdapter = adapter.Adapters.Validator
		data             = make(map[string]interface{})
		userInfo         = make(map[string]any)
	)

	userInfo["user_id"] = c.Locals("user_id")
	userInfo["is_verified"] = c.Locals("is_verified")

	ctxX := context.WithValue(ctx, "user_info", userInfo)

	if err := c.QueryParser(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-GetAllProductList - Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		code, errs := errmsg.Errors(err, request)
		log.Error().Err(err).Msg("handler::ProductHandler-GetAllProductList - Error while validating request")
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	products, meta, err := h.service.GetAllProductList(ctxX, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-GetAllProductList - Error while getting all product list")
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	data["items"] = products
	data["meta"] = meta

	return c.Status(fiber.StatusOK).JSON(response.Success(data, ""))
}
