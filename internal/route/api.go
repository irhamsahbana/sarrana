package route

import (
	integration "codebase-app/internal/integration/fcm"
	"codebase-app/internal/integration/fcm/entity"
	crownerHandler "codebase-app/internal/module/crowner/handler"
	notifHandler "codebase-app/internal/module/notification/handler"
	questionAnswerHandler "codebase-app/internal/module/question_answer/handler"
	regionHandler "codebase-app/internal/module/region/handler"
	reportHandler "codebase-app/internal/module/report/handler"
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
	questionAnswerHandler.NewQAHandler().Register(api)
	reportHandler.NewReportHandler().Register(api)
	notifHandler.NewNotifHandler().Register(api)

	x := integration.NewFCMIntegration()

	api.Get("/ping", func(c *fiber.Ctx) error {
		req := entity.NotifyUserRequest{
			UserId:  "1",
			Title:   "Hello",
			Body:    "World",
			Payload: `{"key": "value"}`,
		}
		x.SendNotifToUser(c.Context(), &req)

		return c.JSON(response.Success("pong", ""))
	})

	// fallback route
	app.Use(func(c *fiber.Ctx) error {
		var (
			method = c.Method()                       // get the request method
			path   = c.Path()                         // get the request path
			query  = c.Context().QueryArgs().String() // get all query params
			ua     = c.Get("User-Agent")              // get the request user agent
			ip     = c.IP()                           // get the request IP
		)

		log.Debug().
			Str("method", method).
			Str("path", path).
			Str("query", query).
			Str("ua", ua).
			Str("ip", ip).
			Msg("Route not found")
		return c.Status(fiber.StatusNotFound).JSON(response.Error("Route not found."))
	})
}
