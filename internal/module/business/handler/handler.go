package handler

import (
	"codebase-app/internal/adapter"
	integfcm "codebase-app/internal/integration/fcm"
	integMixBread "codebase-app/internal/integration/mixbread"
	integSafeGuard "codebase-app/internal/integration/openai-moderation"
	integStripe "codebase-app/internal/integration/stripe"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"
	"codebase-app/internal/module/business/repository"
	"codebase-app/internal/module/business/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type businessHandler struct {
	service       ports.BusinessService
	ServicePublic ports.BusinessPublicService
	svcAdmin      ports.AdminService
}

func NewBusinessHandler(
	stripe integStripe.StripeIntegrationContract,
	fcm integfcm.FCMContract,
	safeGuard integSafeGuard.OpenAIModeration,
	mixBread integMixBread.ServiceMixBread,
) *businessHandler {
	var (
		repo = repository.NewBusinessRepository(mixBread)
		svc  = service.NewBusinessService(repo, stripe, safeGuard, mixBread)

		repoPublic    = repository.NewBusinessPublicRepository()
		servicePublic = service.NewBusinessPublicService(repoPublic)

		repoAdmin    = repository.NewAdminRepository()
		serviceAdmin = service.NewAdminService(repoAdmin, fcm)

		handler = new(businessHandler)
	)
	handler.service = svc
	handler.ServicePublic = servicePublic
	handler.svcAdmin = serviceAdmin

	return handler
}

func (h *businessHandler) Register(router fiber.Router) {
	// public
	router.Post("/register/individual", h.registerPersonal)
	router.Post("/register/company", h.registerCompany)
	router.Get("/services", h.getServices)
	router.Get("/plans", h.getBusinessPlans)
	router.Get("/durations", h.GetBusinessPlansDuration)
	router.Get("/registries/:id", h.getPublicRegistry)

	router.Get("/listings", h.getPublicListings)
	router.Get("/listings/:id", h.getPublicListing)
	router.Post("/listings/:id/clicks", m.UserId, h.clickAnalytics)
	router.Get("/listing-recommendations", m.UserId, h.getListingRecommendations)
	router.Get("/related-listings", h.getPublicRelatedListings)
	router.Get("simillar-listings/:id", h.getPublicSimillarListings)
	// public end

	router.Get("/profiles", m.AuthBearer, h.getProfile)
	router.Patch("/profiles", m.AuthBearer, h.updateProfile)

	router.Post("/rate/:id",
		m.AuthBearer,
		m.AuthRole([]string{"business"}),
		h.rateBusiness,
	)
	router.Get("/listings/:id/histories",
		m.AuthBearer,
		m.AuthRole([]string{"superadmin", "admin", "business"}),
		h.getListingHistories,
	)

	router.Get("/listings/:id/interests", m.AuthBearer, m.AuthRole([]string{"business"}), h.getListingInterests)
	router.Post("/listings/:id/interests", m.AuthBearer, m.AuthRole([]string{"business"}), h.CreateInterestToListing)
	router.Delete("/listings/:id/interests", m.AuthBearer, m.AuthRole([]string{"business"}), h.DeleteInterestToListing)

	router.Get("/interested-listings",
		m.AuthBearer,
		m.AuthRole([]string{"business"}),
		h.getInterestedListings,
	)

	management := router.Group("/management",
		m.AuthBearer,
		m.AuthRole([]string{"superadmin", "admin"}),
	)
	management.Get("/registries", h.getRegistries)
	management.Get("/registries/:id", h.getRegistry)
	management.Post("/registries/:id/document-requests", h.createRegistryDocsRequest)
	management.Patch("/registries/:id/acceptance-status", h.updateRegistryAccStatus)
	management.Delete("/registries/:id", h.deleteAdminRegistry)
	management.Post("/services", h.createService)
	management.Get("/services", h.getServices)
	management.Put("/services/:id", h.updateService)
	management.Delete("/services/:id", h.deleteService)
	management.Get("/listings", h.getAdminListings)
	management.Get("/listings/:id", h.getAdminListing)
	management.Patch("/listings/:id/acceptance-status", h.updateListingStatus)
	management.Patch("/listings/:id", h.updateAdminListing)
	management.Delete("/listings/:id", h.deleteAdminListing)

	publisher := router.Group("/publisher", m.AuthBearer, m.AuthRole([]string{"business"}))
	publisher.Patch("/registry-docs", h.updateRegistryFile)
	publisher.Get("/verification-status", h.getVerificationStatus)
	publisher.Get("/credits", h.getCredits)
	publisher.Post("/listings", h.createListing)
	publisher.Get("/listings", h.getListings)
	publisher.Get("/listings/:id", h.getListing)
	publisher.Post("/listings/:id/re-publish", h.rePublishListing)
	publisher.Patch("/listings/:id", h.updateListing)
	publisher.Delete("/listings/:id", h.deleteListing)
	publisher.Post("/plans", h.buyBusinessPlan)
	publisher.Post("/listing-calculations", h.calculateListing)
}

func (h *businessHandler) getBusinessPlans(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	result, err := h.service.GetPlans(ctx)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) GetBusinessPlansDuration(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	result, err := h.service.GetPlansDuration(ctx)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) getCredits(c *fiber.Ctx) error {
	var (
		l = m.GetLocals(c)
	)

	result, err := h.service.GetCredits(c.Context(), l.GetUserId())
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) getPublicListings(c *fiber.Ctx) error {
	var (
		req = new(entity.GetPublicListingsReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getListings - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getListings - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getListings - Invalid request payload")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.ServicePublic.GetListings(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) getListingHistories(c *fiber.Ctx) error {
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

func (h *businessHandler) getPublicListing(c *fiber.Ctx) error {
	var (
		req = new(entity.GetPublicListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getPublicListing - Failed to parse query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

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

func (h *businessHandler) clickAnalytics(c *fiber.Ctx) error {
	var (
		req = new(entity.ClickAnalyticsReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::clickAnalytics - Failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.ListingId = c.Params("id")
	if l.GetUserId() != "" {
		userId := l.GetUserId()
		req.UserId = &userId
	}

	if l.GetTrackingId() != "" {
		trackingId := l.GetTrackingId()
		req.TrackingId = &trackingId
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::clickAnalytics - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.ClickAnalytics(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *businessHandler) getListingRecommendations(c *fiber.Ctx) error {
	var (
		req = new(entity.GetListingRecommendationsReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getListingRecommendations - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetListingRecommendations(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))

}

func (h *businessHandler) getPublicRelatedListings(c *fiber.Ctx) error {
	var (
		req = new(entity.GetPublicRelatedListingsReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getPublicRelatedListings - Failed to parse query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicRelatedListings - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicRelatedListings - Invalid request payload")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.ServicePublic.GetRelatedListings(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) getPublicSimillarListings(c *fiber.Ctx) error {
	var (
		req = new(entity.GetPublicSimillarListingsReq)
		v   = adapter.Adapters.Validator
	)
	req.Id = c.Params("id")

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getPublicSimillarListings - Failed to parse query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicSimillarListings - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.ServicePublic.GetSimillarListings(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result.Items, ""))
}

func (h *businessHandler) getListing(c *fiber.Ctx) error {
	var (
		req = new(entity.GetListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.Id = c.Params("id")
	req.Role = l.GetRole()
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetListing(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) getListingInterests(c *fiber.Ctx) error {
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

func (h *businessHandler) CreateInterestToListing(c *fiber.Ctx) error {
	var (
		req = new(entity.ToggleListingInterestReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.ListingId = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::interestToListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.CreateInterestToListing(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Listing has been saved to your interest"))
}

func (h *businessHandler) DeleteInterestToListing(c *fiber.Ctx) error {
	var (
		req = new(entity.ToggleListingInterestReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.ListingId = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::interestToListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.DeleteInterestToListing(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *businessHandler) getInterestedListings(c *fiber.Ctx) error {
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

func (h *businessHandler) updateRegistryAccStatus(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateRegistryAccStatusReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::UpdateRegistryAccStatusReq - Failed to parse request body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::UpdateRegistryAccStatusReq - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.svcAdmin.UpdateRegistryAccStatus(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *businessHandler) buyBusinessPlan(c *fiber.Ctx) error {
	var (
		req = new(entity.BuyPlanReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::buyBusinessPlan - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::buyBusinessPlan - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	res, err := h.service.BuyPlan(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(res, ""))
}
