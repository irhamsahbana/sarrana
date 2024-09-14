package route

import (
	integdospace "codebase-app/internal/integration/digitaloceanspace"
	integfcm "codebase-app/internal/integration/fcm"
	integoauthgoogle "codebase-app/internal/integration/oauth2google"
	"codebase-app/internal/middleware"

	articleHandler "codebase-app/internal/module/article/handler"
	crownerHandler "codebase-app/internal/module/crowner/handler"
	msgHandler "codebase-app/internal/module/message/handler"
	notifHandler "codebase-app/internal/module/notification/handler"
	questionAnswerHandler "codebase-app/internal/module/question_answer/handler"
	regionHandler "codebase-app/internal/module/region/handler"
	reportHandler "codebase-app/internal/module/report/handler"
	tagHandler "codebase-app/internal/module/tag/handler"
	userHandler "codebase-app/internal/module/user/handler"
	"codebase-app/pkg/jwthandler"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func SetupRoutes(app *fiber.App) {
	var (
		fcm         = integfcm.NewFCMIntegration()
		dospace     = integdospace.NewDigitalOceanSpaceIntegration()
		oauthgoogle = integoauthgoogle.NewOauth2googleIntegration()
	)

	// add /api prefix to all routes
	api := app.Group("/api")
	regionHandler.NewRegionHandler().Register(api)
	userHandler.NewUserHandler(oauthgoogle, fcm).Register(api)
	tagHandler.NewTagHandler().Register(api)
	crownerHandler.NewCrownerHandler(dospace, fcm).Register(api)
	questionAnswerHandler.NewQAHandler().Register(api)
	reportHandler.NewReportHandler(fcm).Register(api)
	notifHandler.NewNotifHandler().Register(api)
	msgHandler.NewMessageHandler().Register(api)
	articleHandler.NewArticleHandler().Register(api)

	api.Get("/ephemeral-tokens", middleware.AuthBearer, func(c *fiber.Ctx) error {
		var (
			l    = middleware.GetLocals(c)
			data = make(map[string]any)
		)

		payload := jwthandler.CostumClaimsPayloadWs{
			UserId: l.GetUserId(),
			Role:   l.GetRole(),
		}

		token, err := jwthandler.GenerateEphemeralToken(payload)
		if err != nil {
			log.Error().Err(err).Msg("Error while generating aphemeral token")
			return c.JSON(response.Error("Error while generating aphemeral token"))
		}

		data["access_token"] = token

		return c.JSON(response.Success(data, "Aphemeral token generated"))
	})

	// fallback route
	app.Use(func(c *fiber.Ctx) error {
		var (
			method = c.Method()                       // get the request method
			path   = c.Path()                         // get the request path
			query  = c.Context().QueryArgs().String() // get all query params
			ua     = c.Get("User-Agent")              // get the request user agent
			// ip     = c.IP()                           // get the request IP
			ip = c.Get("X-Real-IP") // get the request IP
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
