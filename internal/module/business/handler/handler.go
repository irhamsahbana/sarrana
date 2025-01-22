package handler

import (
	"codebase-app/internal/adapter"
	integSafeGuard "codebase-app/internal/integration/service-safe-guard"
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
	safeGuard integSafeGuard.ServiceSafeGuard,
) *businessHandler {
	var (
		repo = repository.NewBusinessRepository()
		svc  = service.NewBusinessService(repo, stripe, safeGuard)

		repoPublic    = repository.NewBusinessPublicRepository()
		servicePublic = service.NewBusinessPublicService(repoPublic)

		repoAdmin    = repository.NewAdminRepository()
		serviceAdmin = service.NewAdminService(repoAdmin)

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
	router.Get("/profiles", m.AuthBearer, h.getProfile)
	router.Patch("/profiles", m.AuthBearer, h.updateProfile)
	router.Get("/registries/:id", h.getPublicRegistry)

	router.Get("search", h.getPublicSearch)
	router.Get("/listings", h.getPublicListings)
	router.Get("/listings/:id", h.getPublicListing)
	// public end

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
	router.Get("/listings/:id/interests",
		m.AuthBearer,
		m.AuthRole([]string{"business"}),
		h.getListingInterests,
	)

	router.Get("/interested-listings",
		m.AuthBearer,
		m.AuthRole([]string{"client"}),
		h.getInterestedListings,
	)

	management := router.Group("/management",
		m.AuthBearer,
		m.AuthRole([]string{"superadmin", "admin"}),
	)
	management.Get("/registries", h.getRegistries)
	management.Get("/registries/:id", h.getRegistry)
	management.Patch("/registries/:id/acceptance-status", h.updateRegistryAccStatus)
	management.Post("/services", h.createService)
	management.Get("/services", h.getServices)
	management.Put("/services/:id", h.updateService)
	management.Get("/listings", h.getAdminListings)
	management.Get("/listings/:id", h.getAdminListing)
	management.Patch("/listings/:id/acceptance-status", h.updateListingStatus)

	publisher := router.Group("/publisher", m.AuthBearer, m.AuthRole([]string{"business"}))
	publisher.Patch("/registry-docs", h.updateRegistryFile)
	publisher.Get("/credits", h.getCredits)
	publisher.Post("/listings", h.createListing)
	publisher.Get("/listings", h.getListings)
	publisher.Get("/listings/:id", h.getListing)
	publisher.Patch("/listings/:id", h.updateListing)
	publisher.Delete("/listings/:id", h.deleteListing)
	publisher.Post("/plans", h.buyBusinessPlan)
}

func (h *businessHandler) registerPersonal(c *fiber.Ctx) error {
	var (
		req = new(entity.RegisterPersonalReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::registerPersonal - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.RegisterPersonal(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your registration has been completed"))
}

func (h *businessHandler) registerCompany(c *fiber.Ctx) error {
	var (
		req = new(entity.RegisterCompanyReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::registerCompany - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::registerCompany - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::registerCompany - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.RegisterCompany(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your registration has been completed"))
}

func (h *businessHandler) updateRegistryFile(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateRegistryFileReq)
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateRegistryFile - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		req.RemoveFile()
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateRegistryFile - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateRegistryFile(c.Context(), req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *businessHandler) getServices(c *fiber.Ctx) error {
	var (
		req = new(entity.GetServicesReq)
		ctx = c.Context()
	)

	result, err := h.service.GetServices(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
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

func (h *businessHandler) getProfile(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		l   = m.GetLocals(c)
	)

	result, err := h.service.GetProfile(ctx, l.GetUserId())
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) updateProfile(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateProfileReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateProfile - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateProfile - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.Validate(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateProfile - Invalid request payload")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateProfile(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your profile has been updated"))
}

func (h *businessHandler) getRegistries(c *fiber.Ctx) error {
	var (
		req = new(entity.GetAdminRegistriesReq)
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getRegistries - Failed to parse query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getRegistries - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.svcAdmin.GetRegistries(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) getRegistry(c *fiber.Ctx) error {
	var (
		req = new(entity.GetAdminRegistryReq)
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::GetRegistry - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.svcAdmin.GetRegistry(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) getPublicRegistry(c *fiber.Ctx) error {
	var (
		req = new(entity.GetPublicRegistryReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPublicRegistry - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.ServicePublic.GetRegistry(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) createService(c *fiber.Ctx) error {
	var (
		req = new(entity.CreateServiceReq)
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::createService - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::createService - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.svcAdmin.CreateService(c.Context(), req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.Status(201).JSON(response.Success(nil, "Service has been created"))
}

func (h *businessHandler) updateService(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateServiceReq)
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

	if err := h.svcAdmin.UpdateService(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Service has been updated"))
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

func (h *businessHandler) createListing(c *fiber.Ctx) error {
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
		msg = "Your listing has been published"
	} else {
		msg = "Your listing has been created, please make a payment to publish it"
	}

	return c.JSON(response.Success(anything, msg))
}

func (h *businessHandler) getListings(c *fiber.Ctx) error {
	var (
		req = new(entity.GetListingsReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getListings - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	req.SetDefault()
	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getListings - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetListings(ctx, req)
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

func (h *businessHandler) getAdminListings(c *fiber.Ctx) error {
	var (
		req = new(entity.GetAdminListingsReq)
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getAdminListings - Failed to parse query params")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefault()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getAdminListings - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.svcAdmin.GetListings(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) getAdminListing(c *fiber.Ctx) error {
	var (
		req = new(entity.GetAdminListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getAdminListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.svcAdmin.GetListing(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *businessHandler) updateListingStatus(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateListingStatusReq)
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateListingStatus - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.Id = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateListingStatus - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.svcAdmin.UpdateListingStatus(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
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

func (h *businessHandler) getPublicSearch(c *fiber.Ctx) error {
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

func (h *businessHandler) deleteListing(c *fiber.Ctx) error {
	var (
		req = new(entity.DeleteListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	req.Id = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::deleteListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.DeleteListing(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your listing has been deleted"))
}

func (h *businessHandler) updateListing(c *fiber.Ctx) error {
	var (
		req = new(entity.UpdateListingReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::updateListing - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.Id = c.Params("id")
	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::updateListing - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateListing(ctx, req); err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your listing has been updated, please wait for admin acceptance"))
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

func (h *businessHandler) rateBusiness(c *fiber.Ctx) error {
	var (
		req = new(entity.RateBusinessReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::rateBusiness - Failed to parse request body")
		return c.Status(400).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.BusinessId = c.Params("id")

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::rateBusiness - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.RateBusiness(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your rating has been submitted"))
}
