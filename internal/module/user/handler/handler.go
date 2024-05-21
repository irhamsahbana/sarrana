package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/ports"
	"codebase-app/internal/module/user/repository"
	"codebase-app/internal/module/user/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type User struct {
	service ports.UserService
}

func NewUserHandler() *User {
	handler := &User{}

	repo := repository.NewUserRepo()
	service := service.NewUserService(repo)

	handler.service = service

	return handler
}

func (h *User) Register(router fiber.Router) {
	auth := router.Group("/auth")

	auth.Post("/register", h.registerUser)
}

func (h *User) registerUser(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.RegisterRequest{}
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-RegisterUser Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-RegisterUser Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	data, err := h.service.Register(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-RegisterUser Error while registering user")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success(data, ""))
}
