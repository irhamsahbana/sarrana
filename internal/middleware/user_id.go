package middleware

import (
	"codebase-app/pkg/jwthandler"

	"github.com/gofiber/fiber/v2"
)

func UserId(c *fiber.Ctx) error {
	AccessToken := c.Get("Authorization")

	if len(AccessToken) > 7 {
		AccessToken = AccessToken[7:]
	}

	claims, _ := jwthandler.ParseTokenString(AccessToken)

	if claims != nil {
		c.Locals("user_id", claims.UserId)
	} else {
		c.Locals("user_id", "")
	}

	return c.Next()
}
