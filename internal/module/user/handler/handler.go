package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure/config"
	integfcm "codebase-app/internal/integration/fcm"
	integoauthgoogle "codebase-app/internal/integration/oauth2google"
	integtwilio "codebase-app/internal/integration/twilio"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/user/entity"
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
	service      ports.UserService
	oauth2google integoauthgoogle.Oauth2googleContract
	twilio       integtwilio.TwilioIntegrationContract
}

// var googleOauthConfig oauth2.Config

func NewUserHandler(
	oauthgoogle integoauthgoogle.Oauth2googleContract,
	fcm integfcm.FCMContract,
	tw integtwilio.TwilioIntegrationContract,
) *User {
	handler := &User{
		oauth2google: oauthgoogle,
		twilio:       tw,
	}

	repo := repository.NewUserRepo()
	service := service.NewUserService(repo, fcm)

	handler.service = service

	return handler
}

// middleware to limit the number of requests
// based on the environment,
// production: based on the max and expiration, if the limit is reached return 429,
// development: no limit
func userLimiter(max int, exp time.Duration) func(*fiber.Ctx) error {
	env := config.Envs.App.Environtment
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
	auth.Post("/send-phone-verification", userLimiter(1, 2*time.Minute), h.sendPhoneVerificationCode)
	auth.Post("/phone-verification", userLimiter(1, 2*time.Minute), m.AuthBearer, h.verifyPhone)
	auth.Post("/forgot-password", userLimiter(1, 5*time.Minute), h.forgotPassword)
	auth.Post("/validate-reset-password-token", h.validateResetPasswordToken)
	auth.Post("/reset-password", h.resetPassword)
	auth.Get("/:provider", h.socialLogin)
	auth.Get("/:provider/callback", h.socialLoginCallback)

	user.Get("/me", m.AuthBearer, h.me)
	user.Put("/interest", m.AuthBearer, h.updateInterest)
	user.Patch("/password", m.AuthBearer, h.updatePassword)

	user.Get("/profile/:id", m.AuthBearer, h.profile)
	user.Get("/profile/:id/events", m.AuthBearer, h.profileEvents)
	user.Get("/profile/:id/interests", m.AuthBearer, h.profileInterests)
	user.Get("/profile/:id/communities", m.AuthBearer, h.profileCommunities)
	user.Get("/profile/:id/community-tutors", m.AuthBearer, h.profileCommunityTutors)

	user.Patch("/profile", m.AuthBearer, h.updateProfile)
	user.Patch("/profile-picture", m.AuthBearer, h.updateProfilePicture)
	user.Patch("/email", userLimiter(1, 5*time.Minute), m.AuthBearer, h.updateEmail)
	user.Put("/phone-number", m.AuthBearer, userLimiter(1, 5*time.Minute), h.updateBusinessPhone)
	user.Delete("/phone-number", m.AuthBearer, h.deleteBusinessPhone)
	user.Patch("/phone-number", m.AuthBearer, userLimiter(1, 5*time.Minute), h.updatePhone)
}

func (h *User) sendPhoneVerificationCode(c *fiber.Ctx) error {
	var (
		req = new(entity.SendPhoneVerificationCodeReq)
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::sendPhoneVerificationCode - failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::sendPhoneVerificationCode - validation error")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::sendPhoneVerificationCode - validation error")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.twilio.SendVerificationCode(req.Phone); err != nil {
		log.Warn().Err(err).Msg("handler::sendPhoneVerificationCode - failed to send verification code")
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Failed to send verification code"))
	}

	return c.JSON(response.Success(nil, "Verification code sent"))
}

func (h *User) verifyPhone(c *fiber.Ctx) error {
	var (
		req = new(entity.VerifyPhoneReq)
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::verifyPhone - failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.UserId

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::verifyPhone - validation error")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::verifyPhone - validation error")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	_, err := h.twilio.VerifyCode(req.Phone, req.Code)
	if err != nil {
		log.Warn().Err(err).Msg("handler::verifyPhone - failed to verify code")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid verification code"))
	}

	if err := h.service.UpdatePhoneVerication(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Phone number verified"))
}

func (h *User) profile(c *fiber.Ctx) error {
	var (
		req = new(entity.UserProfileRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.ProfileUserId = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::profile - validation error")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.UserProfile(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *User) profileInterests(c *fiber.Ctx) error {
	var (
		req = new(entity.GetProfileInterestsRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::profileInterests - failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = c.Params("id")
	req.SetDefaults()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::profileInterests - validation error")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.GetProfileInterests(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *User) profileEvents(c *fiber.Ctx) error {
	var (
		req = new(entity.GetProfileEventsRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::profileEvents - failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = c.Params("id")
	req.SetDefaults()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::profileEvents - validation error")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.GetProfileEvents(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *User) profileCommunities(c *fiber.Ctx) error {
	var (
		req = new(entity.GetProfileCommunitiesRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::profileCommunities - failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = c.Params("id")
	req.SetDefaults()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::profileCommunities - validation error")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.GetProfileCommunities(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *User) profileCommunityTutors(c *fiber.Ctx) error {
	var (
		req = new(entity.GetProfileCommunityTutorsRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::profileCommunityTutors - failed to parse request query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = c.Params("id")
	req.SetDefaults()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::profileCommunityTutors - validation error")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.GetProfileCommunityTutors(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}
