package handler

import (
	"codebase-app/internal/adapter"
	integSafeGuard "codebase-app/internal/integration/service-safe-guard"
	integStripe "codebase-app/internal/integration/stripe"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"codebase-app/internal/module/commercial/repository"
	"codebase-app/internal/module/commercial/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type commercialHandler struct {
	service       ports.CommercialService
	ServicePublic ports.CommercialPublicService
}

func NewCommercialHandler(
	stripe integStripe.StripeIntegrationContract,
	safeGuard integSafeGuard.ServiceSafeGuard,
) *commercialHandler {
	var (
		repo = repository.NewCommercialRepository()
		svc  = service.NewCommercialService(repo, stripe, safeGuard)

		repoPublic    = repository.NewCommercialPublicRepository()
		servicePublic = service.NewCommercialPublicService(repoPublic)

		handler = new(commercialHandler)
	)
	handler.service = svc
	handler.ServicePublic = servicePublic

	return handler
}

func (h *commercialHandler) Register(router fiber.Router) {
	router.Post("webhook/stripe", h.stripeWebhook)

	// public
	router.Post("/auth/register", h.registerCommercial)
	router.Get("/services", h.getCommercialServices)
	router.Get("/plans", h.getCommercialPlans)
	router.Get("/durations", h.GetCommercialPlansDuration)
	router.Get("/profiles", m.AuthBearer, h.getCommercialProfile)
	router.Patch("/profiles", m.AuthBearer, h.updateCommercialProfile)

	router.Get("search", h.getPublicSearch)
	router.Get("/listings", h.getPublicListings)
	router.Get("/listings/:id", h.getPublicListing)
	// public end

	router.Get("/listings/:id/histories",
		m.AuthBearer,
		m.AuthRole([]string{"superadmin", "admin", "commercial"}),
		h.getListingHistories,
	)
	router.Get("/listings/:id/interests",
		m.AuthBearer,
		m.AuthRole([]string{"commercial"}),
		h.getListingInterests,
	)
	router.Get("/interested-listings",
		m.AuthBearer,
		m.AuthRole([]string{"client"}),
		h.getInterestedListings,
	)

	router.Patch("listings/:id/interests",
		m.AuthBearer,
		m.AuthRole([]string{"client"}),
		h.toggleInterest,
	)

	management := router.Group("/management",
		m.AuthBearer,
		m.AuthRole([]string{"superadmin", "admin"}),
	)
	management.Post("/services", h.createCommService)
	management.Get("/services", h.getCommercialServices)
	management.Put("/services/:id", h.updateCommService)
	management.Get("/listings", h.getCommercialListings)
	management.Get("/listings/:id", h.getCommercialListing)
	management.Patch("/listings/:id/acceptance-status", h.updateAcceptanceStatus)
	management.Get("/commercials", h.getCommercials)
	management.Get("/commercials/:id", h.getCommercial)

	publisher := router.Group("/publisher", m.AuthBearer, m.AuthRole([]string{"commercial"}))
	publisher.Get("/credits", h.getCommercialCredits)
	publisher.Post("/listings", h.createListing)
	publisher.Get("/listings", h.getCommercialListings)
	publisher.Get("/listings/:id", h.getCommercialListing)
	publisher.Patch("/listings/:id", h.updateCommercialListing)
	publisher.Delete("/listings/:id", h.deleteCommercialListing)
	publisher.Post("/plans", h.buyCommercialPlan)
}

func (h *commercialHandler) registerCommercial(c *fiber.Ctx) error {
	var (
		req = new(entity.RegisterCommercialReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::registerCommercial - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::registerCommercial - Invalid request payload")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.RegisterCommercial(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your registration has been completed"))
}

func (h *commercialHandler) getCommercialServices(c *fiber.Ctx) error {
	var (
		req = new(entity.GetCommercialServicesReq)
		ctx = c.Context()
	)

	if c.Path() == "/api/commercials/services" {
		req.IsAccepted = true
	}

	result, err := h.service.GetCommercialServices(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) getCommercialPlans(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	result, err := h.service.GetCommercialPlans(ctx)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) GetCommercialPlansDuration(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	result, err := h.service.GetCommercialPlansDuration(ctx)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) getCommercialProfile(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		l   = m.GetLocals(c)
	)

	result, err := h.service.GetCommercialProfile(ctx, l.GetUserId())
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) updateCommercialProfile(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateCommProfileReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateCommercialProfile - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateCommercialProfile - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateCommercialProfile(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your commercial has been updated"))
}

func (h *commercialHandler) createCommService(c *fiber.Ctx) error {
	var (
		req = new(entity.CreateCommServiceReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::createCommService - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::createCommService - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.CreateCommercialService(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Service has been created"))
}

func (h *commercialHandler) updateCommService(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateCommercialServiceReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateCommService - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateCommService - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateCommercialService(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Service has been updated"))
}

func (h *commercialHandler) getCommercialCredits(c *fiber.Ctx) error {
	var (
		l = m.GetLocals(c)
	)

	result, err := h.service.GetCommercialCredits(c.Context(), l.GetUserId())
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) createListing(c *fiber.Ctx) error {
	var (
		req = new(entity.CreateListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::createCommListing - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		req.RemoveImage()
		log.Warn().Err(err).Any("payload", req).Msg("handler::createCommListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	anything, err := h.service.CreateListing(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	var msg string
	if !req.IsDirect {
		msg = "Your listing has been created, please wait for admin acceptance"
	} else {
		msg = "Your listing has been created, please make a payment to publish it"
	}

	return c.JSON(response.Success(anything, msg))
}

func (h *commercialHandler) getCommercialListings(c *fiber.Ctx) error {
	var (
		req = new(entity.GetCommercialListingsReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getCommercialListings - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	req.SetDefault()
	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getCommercialListings - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetCommercialListings(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) getPublicListings(c *fiber.Ctx) error {
	var (
		req = new(entity.GetPublicListingsReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getPublicListings - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicListings - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if code, errs := req.CustomValidation(); code != 0 {
		log.Warn().Any("payload", req).Msg("handler::getPublicListings - Invalid request payload")
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.ServicePublic.GetListings(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) getListingHistories(c *fiber.Ctx) error {
	var (
		req = new(entity.GetListingHistoriesReq)
		ctx = c.Context()
		l   = m.GetLocals(c)
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getListingHistories - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	req.Id = c.Params("id")
	req.SetDefault()
	req.Role = l.GetRole()
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getListingHistories - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetListingHistories(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) toggleInterest(c *fiber.Ctx) error {
	var (
		req = new(entity.ToggleListingInterestReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.ListingId = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::toggleInterest - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	msg, err := h.service.ToggleListingInterest(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, msg))
}

func (h *commercialHandler) getPublicListing(c *fiber.Ctx) error {
	var (
		req = new(entity.GetPublicListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.ServicePublic.GetListing(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) getPublicSearch(c *fiber.Ctx) error {
	var (
		req = new(entity.GetPublicSearchReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getPublicSearch - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicSearch - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.ServicePublic.GetSearch(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) getCommercialListing(c *fiber.Ctx) error {
	var (
		req = new(entity.GetCommercialListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.Id = c.Params("id")
	req.Role = l.GetRole()
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getCommercialListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetCommercialListing(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) getListingInterests(c *fiber.Ctx) error {
	var (
		req = new(entity.GetListingInterestReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getListingInterests - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	req.ListingId = c.Params("id")
	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getCommercialListingInterest - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetListingInterests(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) getInterestedListings(c *fiber.Ctx) error {
	var (
		req = new(entity.GetInterestedListingsReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getInterestedListings - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getInterestedListings - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetInterestedListings(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) updateAcceptanceStatus(c *fiber.Ctx) error {
	var (
		req = new(entity.AcceptListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateAcceptanceStatus - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateAcceptanceStatus - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.AcceptListing(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *commercialHandler) deleteCommercialListing(c *fiber.Ctx) error {
	var (
		req = new(entity.DeleteCommListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.Id = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::deleteCommercialListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.DeleteCommercialListing(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your listing has been deleted"))
}

func (h *commercialHandler) updateCommercialListing(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateCommListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateCommercialListing - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.Id = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateCommercialListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateCommercialListing(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your listing has been updated, please wait for admin acceptance"))
}

func (h *commercialHandler) getCommercials(c *fiber.Ctx) error {
	var (
		req = new(entity.GetCommercialsReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getCommercials - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getCommercials - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetCommercials(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) getCommercial(c *fiber.Ctx) error {
	var (
		req = new(entity.GetCommercialReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getCommercial - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetCommercial(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *commercialHandler) buyCommercialPlan(c *fiber.Ctx) error {
	var (
		req = new(entity.BuyCommercialPlanReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::buyCommercialPlan - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::buyCommercialPlan - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.BuyCommercialPlan(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *commercialHandler) stripeWebhook(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	err := h.service.StripeWebhook(ctx, c.Body())
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.SendStatus(200)
}
