package handler

import (
	"codebase-app/internal/middleware"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
)

func (h *User) me(c *fiber.Ctx) error {
	var (
		ctx    = c.Context()
		req    = &dto.MeRequest{}
		locals = middleware.Locals{}
	)

	locals = locals.GetLocals(c)

	req.UserId = locals.UserId
	req.Role = locals.Role

	data, err := h.service.Me(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "User not found."))
	}

	if req.Role == "client" {
		return c.Status(fiber.StatusOK).JSON(response.Success(data.Client, ""))
	} else {
		return c.Status(fiber.StatusOK).JSON(response.Success(data.Admin, ""))
	}
}
