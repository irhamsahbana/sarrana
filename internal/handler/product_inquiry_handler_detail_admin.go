package handler

import (
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *ProductInquiryHandler) AdminProductInquiryDetail(c *fiber.Ctx) error {
	var (
		ctx     = c.Context()
		request = c.Params("ulid")
	)

	result, err := h.service.AdminProductInquiryDetail(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductInquiryHandler-AdminProductInquiryDetail unable to get product inquiry detail")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(result, ""))
}
