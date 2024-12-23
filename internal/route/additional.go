package route

import (
	"codebase-app/internal/adapter"
	integfcm "codebase-app/internal/integration/fcm"
	fcmEnt "codebase-app/internal/integration/fcm/entity"
	integration "codebase-app/internal/integration/service-safe-guard"
	"codebase-app/internal/middleware"
	"codebase-app/pkg/jwthandler"
	"codebase-app/pkg/response"
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
	"github.com/typesense/typesense-go/typesense/api/pointer"
	apits "github.com/typesense/typesense-go/v2/typesense/api"
)

func testingSection(api fiber.Router, fcm integfcm.FCMContract) {
	api.Post("/test", func(c *fiber.Ctx) error {

		safeService := integration.NewServiceSafeGuard()

		type req struct {
			Image string `json:"image" validate:"base64"`
		}

		var r req

		if err := c.BodyParser(&r); err != nil {
			log.Error().Err(err).Msg("Error while parsing request")
			return c.JSON(response.Error("Error while parsing request"))
		}

		if err := adapter.Adapters.Validator.Validate(r); err != nil {
			log.Error().Err(err).Msg("Error while validating request")
			return c.JSON(response.Error(err.Error()))
		}

		isSafe, err := safeService.IsImageSafe(c.Context(), &r.Image)
		if err != nil {
			log.Error().Err(err).Msg("Error while checking image safety")
			return c.JSON(response.Error("Error while checking image safety"))
		}

		return c.JSON(response.Success(isSafe, "Image safety checked"))
	})

}

func ephemeralTokenHandler(c *fiber.Ctx) error {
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
}

func fallbackHandler(c *fiber.Ctx) error {
	var (
		method = c.Method()                       // get the request method
		path   = c.Path()                         // get the request path
		query  = c.Context().QueryArgs().String() // get all query params
		ua     = c.Get("User-Agent")              // get the request user agent
		ip     = c.Get("X-Real-IP")               // get the request IP
	)

	log.Debug().
		Str("method", method).
		Str("path", path).
		Str("query", query).
		Str("ua", ua).
		Str("ip", ip).
		Msg("Route not found")
	return c.Status(fiber.StatusNotFound).JSON(response.Error("Route not found."))
}

func somethingToTest(api fiber.Router, fcm integfcm.FCMContract) {
	// This is just a function to test the code snippet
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

	api.Get("/search-documents", func(c *fiber.Ctx) error {
		ts := adapter.Adapters.TypesenseClient

		searchParams := &apits.SearchCollectionParams{
			Q:        pointer.String(c.Query("q")),
			QueryBy:  pointer.String("company_name"),
			FilterBy: pointer.String("num_employees:>100"),
			// SortBy:   &([]string{"num_employees:desc"}),
			SortBy: pointer.String("num_employees:desc"),
		}

		result, err := ts.Collection("companies").Documents().Search(context.Background(), searchParams)
		if err != nil {
			log.Fatal().Msgf("Error while searching documents: %v", err)
		}

		return c.JSON(response.Success(result, "Search Result"))
	})
}
