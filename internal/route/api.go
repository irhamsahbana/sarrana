package route

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure/config"
	integdospace "codebase-app/internal/integration/digitaloceanspace"
	integfcm "codebase-app/internal/integration/fcm"
	fcmEnt "codebase-app/internal/integration/fcm/entity"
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

	if config.Envs.App.Environtment != "production" {
		// for testing purpose
		api.Get("/superadmin-channels", func(c *fiber.Ctx) error {
			topic := fcmEnt.TOPIC_NOTIFICATION_FOR_SUPERADMIN

			query := `
				SELECT uft.fcm_token
					FROM user_fcm_tokens uft
					LEFT JOIN users u ON uft.user_id = u.id
					LEFT JOIN roles r ON u.role_id = r.id
					WHERE r.name = 'superadmin'
			`

			var fcmTokens []string

			err := adapter.Adapters.CrownersPostgres.SelectContext(c.Context(), &fcmTokens, query)
			if err != nil {
				log.Error().Err(err).Msg("Error while getting superadmin user ids")
				return c.JSON(response.Error("Error while getting superadmin user ids"))
			}

			log.Debug().Any("fcmTokens", fcmTokens).Msg("Superadmin fcm tokens")
			fcm.SubcribeToTopic(c.Context(), topic, fcmTokens)
			return c.JSON(response.Success(nil, "Superadmins added to channels"))
		})
	}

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
