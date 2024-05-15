package handler

import (
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *LeadHandler) LeadDetail(c *fiber.Ctx) error {
	var (
		ctx  = c.Context()
		ulid = c.Params("ulid")
	)

	if ulid == "" {
		errs := make(map[string][]string, 0)
		errs["ulid"] = []string{"ULId is required"}
		return c.Status(fiber.StatusBadRequest).
			JSON(response.ErrorsWithMessage(errs, "ULId is required", nil))
	}

	result, err := h.service.LeadDetail(ctx, ulid)
	if err != nil {
		_, ok := err.(*errmsg.HttpError)
		if ok {
			code, errs := errmsg.Errors[error](err)
			return c.Status(code).JSON(response.Error(errs))
		}

		log.Error().Err(err).Msg("handler::LeadHandler-LeadDetail - Error while finding lead")
		return c.Status(fiber.StatusInternalServerError).
			JSON(response.Error("Error while finding lead"))
	}

	if result == nil {
		return c.Status(fiber.StatusNotFound).
			JSON(response.Error("Lead not found"))
	}

	return c.Status(fiber.StatusOK).
		JSON(response.Success(result, ""))
}
