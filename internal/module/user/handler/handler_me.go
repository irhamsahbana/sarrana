package handler

import (
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *User) me(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.MeRequest{}
	)

	userId, ok := c.Locals("user_id").(string)
	if !ok {
		log.Warn().Msg("handler::userHandler-me Error while fetching user")
		return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorsWithMessage(nil, "Unauthorized."))
	}

	role, ok := c.Locals("role").(string)
	if !ok {
		log.Warn().Msg("handler::userHandler-me Error while fetching user")
		return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorsWithMessage(nil, "Unauthorized."))
	}

	req.UserId = userId
	req.Role = role

	data, err := h.service.Me(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::userHandler-me Error while fetching user")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "User not found."))
	}

	if role == "client" {
		return c.Status(fiber.StatusOK).JSON(response.Success(data.Client, ""))
	} else {
		return c.Status(fiber.StatusOK).JSON(response.Success(data.Admin, ""))
	}
}
