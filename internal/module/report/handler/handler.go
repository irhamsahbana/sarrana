package handler

import (
	"codebase-app/internal/adapter"
	integfcm "codebase-app/internal/integration/fcm"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/report/entity"
	"codebase-app/internal/module/report/ports"
	"codebase-app/internal/module/report/repository"
	"codebase-app/internal/module/report/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type reportHandler struct {
	service ports.ReportService
}

func NewReportHandler(fcm integfcm.FCMContract) *reportHandler {
	var (
		repo    = repository.NewReportRepository()
		service = service.NewReportService(repo, fcm)
		handler = new(reportHandler)
	)

	handler.service = service

	return handler
}

func (h *reportHandler) Register(router fiber.Router) {
	report := router.Group("/reports")

	report.Get("/reasons", h.getReportReasons)
	report.Post("/entities", m.AuthBearer, h.createReport)

	router.Post("/admin-management/reports",
		m.AuthBearer,
		m.AuthRole([]string{"admin"}),
		h.assignReportAdmin,
	)
	reportAdmin := router.Group("/admin-management/reports", m.AuthBearer, m.AuthRole([]string{"superadmin", "admin"}))
	reportAdmin.Get("/", h.getReportsAdmin)
	reportAdmin.Get("/:report_id", h.getReportAdmin)
	reportAdmin.Patch("/:report_id/take-actions", h.takeActionReportAdmin)
}

func (h *reportHandler) getReportReasons(c *fiber.Ctx) error {
	var ctx = c.Context()

	result, err := h.service.GetReportReasons(ctx)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *reportHandler) createReport(c *fiber.Ctx) error {
	var (
		req = new(entity.CreateReportRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::createReport failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::createReport failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := req.CustomValidation(); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::createReport failed to validate request")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.CreateReport(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *reportHandler) getReportsAdmin(c *fiber.Ctx) error {
	var (
		req = entity.GetReportsRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::getReportsAdmin failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.SetDefaults()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getReportsAdmin failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetReports(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *reportHandler) getReportAdmin(c *fiber.Ctx) error {
	var (
		req = entity.GetReportRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.ParamsParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::getReportAdmin failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getReportAdmin failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetReport(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *reportHandler) takeActionReportAdmin(c *fiber.Ctx) error {
	var (
		req = entity.TakeActionReportRequest{}
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	req.Id = c.Params("report_id")

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::takeActionReportAdmin failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.TakeActionReport(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Action has been taken"))
}

func (h *reportHandler) assignReportAdmin(c *fiber.Ctx) error {
	var (
		req = new(entity.NotifySuperadminRequest)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::assignReportAdmin failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::assignReportAdmin failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.NotifySuperadmin(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Report has been assigned"))
}
