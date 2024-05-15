package middleware

import (
	"codebase-app/internal/repositories/pg"
	"codebase-app/pkg/jwthandler"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func GenerateLeadMiddleware(c *fiber.Ctx) error {
	var (
		ctx         = c.Context()
		AccessToken = c.Get("Authorization")
	)

	// If the cookie is not set, return an unauthorized status
	if AccessToken == "" {
		return c.Next()
	}

	// remove the Bearer prefix
	if len(AccessToken) > 7 {
		AccessToken = AccessToken[7:]
	}

	// Parse the JWT string and store the result in `claims`
	claims, err := jwthandler.ParseTokenString(AccessToken)
	if err != nil {
		return c.Next()
	}

	authRepo := pg.NewAuthRepository()

	user, err := authRepo.FindById(ctx, claims.UserId)
	if err != nil {
		log.Error().Err(err).Msg("middleware::GenerateLeadMiddleware - Unauthorized [User not found]")
		return c.Next()
	}

	c.Locals("user_id", claims.UserId)
	c.Locals("is_verified", user.EmailVerifiedAt != nil)

	// If the token is valid, pass the request to the next handler
	return c.Next()
}
