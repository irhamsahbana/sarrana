package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		request          = &dto.LoginRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.BodyParser(request); err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-Login - Error while parsing request body")
		return c.Status(fiber.StatusBadRequest).
			JSON(response.Error(err))
	}

	if err := validatorAdapter.Validate(request); err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-Login - Error while validating request")
		code, errors := errmsg.Errors(err, request)
		return c.Status(code).JSON(response.Error(errors))
	}

	data, err := h.service.Login(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::AuthHandler-Login - Error while login")
		_, errors := errmsg.Errors[error](err, nil)
		return c.Status(http.StatusBadRequest).JSON(response.ErrorsWithMessage(errors, "Invalid credential.", nil))
	}

	// Set cookie
	// var (
	// 	env    = infrastructure.Envs.App.Environtment
	// 	secure = env == "production"
	// )
	// if request.RememberMe {
	// 	c.Cookie(&fiber.Cookie{
	// 		Name:     "access_token",
	// 		Value:    data.AccessToken,
	// 		Expires:  time.Now().UTC().Add(365 * 24 * time.Hour),
	// 		HTTPOnly: true,
	// 		Secure:   secure,
	// 	})
	// }

	return c.Status(fiber.StatusOK).JSON(response.Success(data, ""))
}
