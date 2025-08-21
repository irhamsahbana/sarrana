package middleware

import (
	"codebase-app/pkg/jwthandler"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/oklog/ulid/v2"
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

	// set cookie with key tracking_id if not exists
	if c.Cookies("tracking_id") == "" {
		val := ulid.Make().String()
		c.Cookie(&fiber.Cookie{
			Name:     "tracking_id",
			Value:    val,
			Path:     "/",
			Domain:   "", // REMOVE this to work on localhost
			Expires:  time.Now().Add(24 * time.Hour),
			HTTPOnly: true,  // Prevents access via JavaScript
			Secure:   false, // MUST BE FALSE FOR LOCALHOST
			SameSite: "Lax", // Change to "None" when testing cross-site
		})

		c.Locals("tracking_id", val)
	} else {
		c.Locals("tracking_id", c.Cookies("tracking_id"))
	}

	return c.Next()
}
