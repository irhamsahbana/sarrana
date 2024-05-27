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
	user.Put("/update-interest", m.AuthBearer, h.updateInterest)
	user.Patch("/update-profile", m.AuthBearer, h.updateProfile)
}

func (h *User) updateInterest(c *fiber.Ctx) error {
	var (
		req = &dto.UpdateInterestRequest{}
		v   = adapter.Adapters.Validator
		l   = m.Locals{}
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::User-updateInterest failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetLocals(c).UserId

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Msg("handler::User-updateInterest failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateInterest(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *User) updateProfile(c *fiber.Ctx) error {
	var (
		req    = &dto.UpdateProfileRequest{}
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::User-updateProfile failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = locals.GetLocals(c).UserId

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("request", req).Msg("handler::User-updateProfile failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateProfile(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your profile has been updated"))
}
