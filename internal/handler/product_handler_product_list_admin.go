package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *ProductHandler) AdminProductList(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		validatorAdapter = adapter.Adapters.Validator
		request          = &dto.AdminProductListRequest{}
	)

	if err := c.QueryParser(request); err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminProductList - Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		code, errs := errmsg.Errors(err, request)
		log.Error().Err(err).Msg("handler::ProductHandler-AdminProductList - Error while validating request")
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	products, meta, err := h.service.AdminProductList(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminProductList - Error while getting admin product list")
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error(err.Error()))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(fiber.Map{
		"items": products,
		"meta":  meta,
	}, ""))
}

func (h *ProductHandler) AdminCreateProduct(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		validatorAdapter = adapter.Adapters.Validator
		req              = &dto.AdminCreateProductRequest{}
		userIdString     = c.Locals("user_id")
	)

	if userId, ok := userIdString.(int64); !ok {
		log.Error().Msg("handler::ProductHandler-AdminCreateProduct - Error while getting user_id from context")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Error while getting user_id from context"))
	} else {
		req.UserId = userId
	}

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminCreateProduct - Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		log.Error().Err(err).Msg("handler::ProductHandler-AdminCreateProduct - Error while validating request")
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	res, err := h.service.AdminCreateProduct(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminCreateProduct - Error while creating product")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success(res, ""))
}

func (h *ProductHandler) AdminDeleteProduct(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.AdminDeleteProductRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.ParamsParser(req); err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminDeleteProduct - Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		log.Error().Err(err).Msg("handler::ProductHandler-AdminDeleteProduct - Error while validating request")
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	if err := h.service.AdminDeleteProduct(ctx, req); err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminDeleteProduct - Error while deleting product")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(nil, ""))
}

func (h *ProductHandler) AdminUpdateProduct(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.AdminUpdateProductRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.ParamsParser(req); err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminUpdateProduct - Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminUpdateProduct - Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		log.Error().Err(err).Msg("handler::ProductHandler-AdminUpdateProduct - Error while validating request")
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	res, err := h.service.AdminUpdateProduct(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-AdminUpdateProduct - Error while updating product")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(res, ""))
}
