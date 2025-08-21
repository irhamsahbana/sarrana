package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func AccessLog(c *fiber.Ctx) error {
	var (
		method = c.Method()                       // get the request method
		path   = c.Path()                         // get the request path
		query  = c.Context().QueryArgs().String() // get all query params
		ua     = c.Get("User-Agent")              // get the request user agent
		ip     = c.Get("X-Real-IP")               // get the request IP
	)

	log.Info().
		Str("method", method).
		Str("path", path).
		Str("query", query).
		Str("ua", ua).
		Str("ip", ip).
		Msg("access log")
	return c.Next()
}
