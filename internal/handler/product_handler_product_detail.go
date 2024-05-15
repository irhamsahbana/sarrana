package handler

import (
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *ProductHandler) GetProductDetail(c *fiber.Ctx) error {
	var (
		ctx         = c.Context()
		slugProduct = c.Params("slug_product")
		request     = &dto.ProductDetailRequest{
			SlugProduct: slugProduct,
		}
	)

	product, err := h.service.GetProductDetail(ctx, request)
	if err != nil {
		log.Error().Err(err).Msg("handler::ProductHandler-GetProductDetail - Error while getting product detail")
		if err == errmsg.ErrNotFound {
			return c.Status(fiber.StatusNotFound).JSON(response.Error("Not Found!"))
		}

		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("Internal Server Error"))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(product, ""))
}
