package handler

import (
	"codebase-app/internal/adapter"
	m "codebase-app/internal/middleware"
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
	user := router.Group("/user")

	auth.Post("/register", h.registerUser)
	auth.Post("/login", h.login)
	auth.Post("/email-verification", h.verifyEmail)
	auth.Post("/resend-verification", m.AuthBearer, h.resendEmailVerification)
	auth.Post("/forgot-password", h.forgotPassword)
	auth.Post("/validate-reset-password-token", h.validateResetPasswordToken)
	auth.Post("/reset-password", h.resetPassword)

	user.Get("/me", m.AuthBearer, h.me)
	user.Patch("/update-password", m.AuthBearer, h.updatePassword)
}

func (h *User) registerUser(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.RegisterRequest{}
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-registerUser Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-registerUser Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	data, err := h.service.Register(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-registerUser Error while registering user")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success(data, ""))
}

func (h *User) login(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.LoginRequest{}
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-login Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-login Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	data, err := h.service.Login(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-login Error while logging in user")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "Invalid credentials."))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(data, ""))
}

func (h *User) me(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.MeRequest{}
	)

	userId, ok := c.Locals("user_id").(string)
	if !ok {
		log.Warn().Msg("handler::userHandler-me Error while fetching user")
		return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorsWithMessage(nil, "Unauthorized."))
	}

	role, ok := c.Locals("role").(string)
	if !ok {
		log.Warn().Msg("handler::userHandler-me Error while fetching user")
		return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorsWithMessage(nil, "Unauthorized."))
	}

	req.UserId = userId
	req.Role = role

	data, err := h.service.Me(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-me Error while fetching user")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "User not found."))
	}

	if role == "client" {
		return c.Status(fiber.StatusOK).JSON(response.Success(data.Client, ""))
	} else {
		return c.Status(fiber.StatusOK).JSON(response.Success(data.Admin, ""))
	}
}

func (h *User) updatePassword(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.UpdatePasswordRequest{}
		v   = adapter.Adapters.Validator
	)

	userId, ok := c.Locals("user_id").(string)
	if !ok {
		log.Warn().Msg("handler::userHandler-updatePassword Error while fetching user")
		return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorsWithMessage(nil, "Unauthorized."))
	}

	req.UserId = userId

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-updatePassword Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::userHandler-updatePassword Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.UpdatePassword(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-updatePassword Error while updating password")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}
