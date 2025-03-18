package route

import (
	"codebase-app/internal/infrastructure/config"
	integdospace "codebase-app/internal/integration/digitaloceanspace"
	integfcm "codebase-app/internal/integration/fcm"
	integMixBread "codebase-app/internal/integration/mixbread"
	integoauthgoogle "codebase-app/internal/integration/oauth2google"
	integSafeGuard "codebase-app/internal/integration/openai-moderation"
	integstripe "codebase-app/internal/integration/stripe"
	integtwilio "codebase-app/internal/integration/twilio"
	"codebase-app/internal/middleware"

	articleHandler "codebase-app/internal/module/article/handler"
	businessHandler "codebase-app/internal/module/business/handler"
	commercialHandler "codebase-app/internal/module/commercial/handler"
	crownerHandler "codebase-app/internal/module/crowner/handler"
	msgHandler "codebase-app/internal/module/message/handler"
	notifHandler "codebase-app/internal/module/notification/handler"
	paymentHandler "codebase-app/internal/module/payment/handler"
	questionAnswerHandler "codebase-app/internal/module/question_answer/handler"
	regionHandler "codebase-app/internal/module/region/handler"
	reportHandler "codebase-app/internal/module/report/handler"
	tagHandler "codebase-app/internal/module/tag/handler"
	userHandler "codebase-app/internal/module/user/handler"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	var (
		fcm         = integfcm.NewFCMIntegration()
		dospace     = integdospace.NewDigitalOceanSpaceIntegration()
		oauthgoogle = integoauthgoogle.NewOauth2googleIntegration()
		stripe      = integstripe.NewStripeIntegration()
		twilio      = integtwilio.NewTwilioIntegration()
		safeGuard   = integSafeGuard.NewOpenAIModeration()
		mixBread    = integMixBread.NewServiceMixBread()
	)

	// add /api prefix to all routes
	api := app.Group("/api")
	regionHandler.NewRegionHandler().Register(api)
	userHandler.NewUserHandler(oauthgoogle, fcm, twilio).Register(api)
	tagHandler.NewTagHandler().Register(api)
	crownerHandler.NewCrownerHandler(dospace, fcm).Register(api)
	questionAnswerHandler.NewQAHandler(safeGuard, mixBread).Register(api)
	reportHandler.NewReportHandler(fcm).Register(api)
	notifHandler.NewNotifHandler().Register(api)
	msgHandler.NewMessageHandler(mixBread).Register(api.Group("/messages"))
	articleHandler.NewArticleHandler(mixBread).Register(api)
	commercialHandler.NewCommercialHandler(stripe, safeGuard).Register(api.Group("/commercials"))
	paymentHandler.NewPaymentHandler(stripe).Register(api.Group("/payments"))
	businessHandler.NewBusinessHandler(stripe, fcm, safeGuard, mixBread).Register(api.Group("/businesses"))

	if config.Envs.App.Environtment != "production" {
		testingSection(api, fcm)
	}

	api.Get("/ephemeral-tokens", middleware.AuthBearer, ephemeralTokenHandler)
	app.Use(fallbackHandler)
}
