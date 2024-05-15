package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type MemberManagementHandler struct {
	service ports.MemberManagementService
}

func NewMemberManagementHandler(s ports.MemberManagementService) *MemberManagementHandler {
	return &MemberManagementHandler{
		service: s,
	}
}

func (h *MemberManagementHandler) MemberList(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.MemberListRequest{}
		data             = make(map[string]interface{})
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.QueryParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, meta, err := h.service.MemberList(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	data["items"] = result
	data["meta"] = meta

	return c.JSON(response.Success(data, ""))
}

func (h *MemberManagementHandler) MemberDetail(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.MemberDetailRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.ParamsParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.MemberDetail(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *MemberManagementHandler) DeleteMember(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.DeleteMemberRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.ParamsParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	err := h.service.DeleteMember(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *MemberManagementHandler) CreateMember(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.CreateMemberRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.CreateMember(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}

func (h *MemberManagementHandler) UpdateMember(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.UpdateMemberRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.ParamsParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	result, err := h.service.UpdateMember(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(result, ""))
}
