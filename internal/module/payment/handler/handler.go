package handler

import (
	"codebase-app/internal/adapter"
	integration "codebase-app/internal/integration/stripe"

	"codebase-app/internal/module/payment/entity"
	"codebase-app/internal/module/payment/ports"
	"codebase-app/internal/module/payment/repository"
	"codebase-app/internal/module/payment/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type paymentHandler struct {
	service ports.PaymentService
}

func NewPaymentHandler(
	stripe integration.StripeIntegrationContract,
) *paymentHandler {
	var (
		repo    = repository.NewPaymentRepository()
		svc     = service.NewPaymentService(repo, stripe)
		handler = new(paymentHandler)
	)
	handler.service = svc

	return handler
}

func (h *paymentHandler) Register(router fiber.Router) {
	router.Get("/verify", h.getPaymentDetail)
	router.Post("webhook/stripe", h.stripeWebhook)
}

func (h *paymentHandler) getPaymentDetail(c *fiber.Ctx) error {
	var (
		req = new(entity.GetPaymentDetailReq)
		ctx = c.Context()
		v   = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::getPaymentVerfication - Failed to parse query params")
		return c.Status(400).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::getPaymentVerfication - Invalid request payload")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.GetPaymentDetail(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *paymentHandler) stripeWebhook(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	err := h.service.StripeWebhook(ctx, c.Body(), c.Get("Stripe-Signature"))
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.SendStatus(200)
}
