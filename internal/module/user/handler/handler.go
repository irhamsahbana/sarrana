package handler

import (
	"codebase-app/internal/infrastructure/config"
	integration "codebase-app/internal/integration/oauth2google"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/user/ports"
	"codebase-app/internal/module/user/repository"
	"codebase-app/internal/module/user/service"
	"codebase-app/pkg/response"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	// "golang.org/x/oauth2"
	// "golang.org/x/oauth2/google"
)

type User struct {
	service      ports.UserService
	oauth2google integration.Oauth2googleContract
}

// var googleOauthConfig oauth2.Config

func NewUserHandler() *User {
	// var googleOauthCfg = oauth2.Config{
	// 	ClientID:     config.Envs.Oauth.Google.ClientId,
	// 	ClientSecret: config.Envs.Oauth.Google.ClientSecret,
	// 	RedirectURL:  config.Envs.Oauth.Google.RedirectURL,
	// 	Scopes:       []string{"email", "profile"},
	// 	Endpoint:     google.Endpoint,
	// }

	// googleOauthConfig = googleOauthCfg
	handler := &User{
		oauth2google: integration.NewOauth2googleIntegration(
			config.Envs.Oauth.Google.ClientId,
			config.Envs.Oauth.Google.ClientSecret,
			config.Envs.Oauth.Google.RedirectURL,
		),
	}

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
	auth.Post("/forgot-password", userLimiter(1, 5*time.Minute), h.forgotPassword)
	auth.Post("/validate-reset-password-token", h.validateResetPasswordToken)
	auth.Post("/reset-password", h.resetPassword)
	auth.Get("/:provider", h.socialLogin)
	auth.Get("/:provider/callback", h.socialLoginCallback)

	user.Get("/me", m.AuthBearer, h.me)
	user.Put("/interest", m.AuthBearer, h.updateInterest)
	user.Patch("/password", m.AuthBearer, h.updatePassword)
	user.Patch("/profile", m.AuthBearer, h.updateProfile)
	user.Patch("/profile-picture", m.AuthBearer, h.updateProfilePicture)
	user.Patch("/email", userLimiter(1, 5*time.Minute), m.AuthBearer, h.updateEmail)
	user.Patch("/phone-number", m.AuthBearer, userLimiter(1, 5*time.Minute), h.updatePhone)
}
