package handler

import (
	"codebase-app/internal/core/ports"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type CountryHandler struct {
	service ports.CountryService
}

func NewCountryHandler(countryService ports.CountryService) *CountryHandler {
	return &CountryHandler{countryService}
}

func (h *CountryHandler) FindAll(c *fiber.Ctx) error {
	ctx := c.Context()
	result, err := h.service.FindAll(ctx)
	if err != nil {
		log.Error().Err(err).Msg("handler::CountryHandler-FindAll - Error while finding countries")
		return c.Status(fiber.StatusInternalServerError).
			JSON(response.Error("Error while finding countries"))
	}

	return c.Status(fiber.StatusOK).
		JSON(response.Success(result, ""))
}
