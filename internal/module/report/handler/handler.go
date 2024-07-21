package handler

import (
	"codebase-app/internal/adapter"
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

func NewReportHandler() *reportHandler {
	repo := repository.NewReportRepository()
	service := service.NewReportService(repo)

	return &reportHandler{
		service: service,
	}
}

func (h *reportHandler) Register(router fiber.Router) {
	report := router.Group("/reports")

	report.Get("/reasons", h.getReportReasons)
	report.Post("/entities", m.AuthBearer, h.createReport)

	reportAdmin := router.Group("/admin-management/reports", m.AuthBearer, m.AuthRole([]string{"superadmin", "admin"}))
	reportAdmin.Get("/", h.getReportsAdmin)
	reportAdmin.Get("/:report_id", h.getReportAdmin)
	reportAdmin.Patch("/:report_id/take_actions", h.updateReportAdmin)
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
		req    = entity.CreateReportRequest{}
		ctx    = c.Context()
		v      = adapter.Adapters.Validator
		locals = m.Locals{}
		l      = locals.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::createReport failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::createReport failed to validate request")
		code, errs := errmsg.Errors(err, &req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.CreateReport(ctx, &req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *reportHandler) getReportsAdmin(c *fiber.Ctx) error {
	return nil
}

func (h *reportHandler) getReportAdmin(c *fiber.Ctx) error {
	return nil
}

func (h *reportHandler) updateReportAdmin(c *fiber.Ctx) error {
	return nil
}
