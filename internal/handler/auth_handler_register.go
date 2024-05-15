package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		request          = &dto.RegisterRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.BodyParser(request); err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-Register - Error while parsing request body")
		return c.Status(fiber.StatusBadRequest).
			JSON(response.Error(err))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-Register - Error while validating request")
		code, errors := errmsg.Errors(err, request)
		return c.Status(code).
			JSON(response.Error(errors))
	}

	err := h.service.Register(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-Register - Error while registering user")
		code, errors := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errors, "", nil))
	}

	return c.Status(fiber.StatusCreated).
		JSON(response.Success(nil, ""))
}
