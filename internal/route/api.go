package route

import (
	crownerHandler "codebase-app/internal/module/crowner/handler"
	regionHandler "codebase-app/internal/module/region/handler"
	tagHandler "codebase-app/internal/module/tag/handler"
	userHandler "codebase-app/internal/module/user/handler"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func SetupRoutes(app *fiber.App) {
	// add /api prefix to all routes
	api := app.Group("/api")
	regionHandler.NewRegionHandler().Register(api)
	userHandler.NewUserHandler().Register(api)
	tagHandler.NewTagHandler().Register(api)
	crownerHandler.NewCrownerHandler().Register(api)

	// fallback route
	app.Use(func(c *fiber.Ctx) error {
		log.Info().Msg("Route not found.")
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Route not found."))
	})
}
