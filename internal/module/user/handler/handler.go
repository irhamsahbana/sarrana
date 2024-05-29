package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/ports"
	"codebase-app/internal/module/user/repository"
	"codebase-app/internal/module/user/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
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

// middleware to limit the number of requests
// based on the environment,
// production: based on the max and expiration, if the limit is reached return 429,
// development: no limit
func userLimiter(max int, exp time.Duration) func(*fiber.Ctx) error {
	env := infrastructure.Envs.App.Environtment
	if env == "production" {
		limiterCfg := limiter.Config{
			Max:        max,
			Expiration: exp,
			LimitReached: func(c *fiber.Ctx) error {
				return c.Status(fiber.StatusTooManyRequests).JSON(response.Error("Too many requests, please try again later"))
			},
		}

		return limiter.New(limiterCfg)
	}

	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}

func (h *User) Register(router fiber.Router) {
	auth := router.Group("/auth")
	user := router.Group("/user")

	auth.Post("/register", h.registerUser)
	auth.Post("/login", h.login)
	auth.Post("/email-verification", userLimiter(1, 5*time.Minute), h.verifyEmail)
	auth.Post("/resend-verification", m.AuthBearer, userLimiter(1, 5*time.Minute), h.resendEmailVerification)
	auth.Post("/forgot-password", userLimiter(1, 5*time.Minute), h.forgotPassword)
	auth.Post("/validate-reset-password-token", h.validateResetPasswordToken)
	auth.Post("/reset-password", h.resetPassword)

	user.Get("/me", m.AuthBearer, h.me)
	user.Put("/interest", m.AuthBearer, h.updateInterest)
	user.Patch("/password", m.AuthBearer, h.updatePassword)
	user.Patch("/profile", m.AuthBearer, h.updateProfile)
	user.Patch("/profile-picture", m.AuthBearer, h.updateProfilePicture)
	user.Patch("/email", userLimiter(1, 5*time.Minute), m.AuthBearer, h.updateEmail)
	user.Patch("/phone-number", m.AuthBearer, userLimiter(1, 5*time.Minute), h.updatePhone)
}

func (h *User) updateInterest(c *fiber.Ctx) error {
	var (
		req = &dto.UpdateInterestRequest{}
		v   = adapter.Adapters.Validator
		l   = m.Locals{}
	)

	if err := c.BodyParser(req); err != nil {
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

func (h *User) updateEmail(c *fiber.Ctx) error {
	var (
		req    = &dto.UpdateEmailRequest{}
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
	)

	locals = locals.GetLocals(c)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updateEmail failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = locals.UserId
	req.Role = locals.Role

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updateEmail failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateEmail(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your email has been updated, please verify your email"))
}

func (h *User) updatePhone(c *fiber.Ctx) error {
	var (
		req    = &dto.UpdatePhoneRequest{}
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
	)

	locals = locals.GetLocals(c)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updatePhone failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = locals.UserId
	req.Role = locals.Role

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updatePhone failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdatePhoneNumber(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your phone number has been updated, please verify your phone number"))
}

func (h *User) updateProfilePicture(c *fiber.Ctx) error {
	var (
		req    = &dto.UpdateProfilePicRequest{}
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
	)

	locals = locals.GetLocals(c)

	profilePic, err := c.FormFile("profile_picture")
	if err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updateProfilePicture failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = locals.GetUserId()
	req.Role = locals.GetRole()
	req.ProfilePic = profilePic

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updateProfilePicture failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	data, err := h.service.UpdateProfilePicture(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(data, "Your profile picture has been updated"))
}
