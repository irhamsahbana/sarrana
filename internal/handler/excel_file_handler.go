package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type ExcelFileHandler struct {
	service ports.ExcelFileService
}

func NewExcelProductHandler(s ports.ExcelFileService) *ExcelFileHandler {
	return &ExcelFileHandler{s}
}

func (h *ExcelFileHandler) ImportAndSave(c *fiber.Ctx) error {
	var (
		ctx     = c.Context()
		request = &dto.UpsertExcelFileRequest{}
	)

	userId, ok := c.Locals("user_id").(int64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized"))
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Error while getting file"))
	}

	request.UserId = userId
	request.File = file

	res, err := h.service.ImportAndSave(ctx, request)
	if err != nil {
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(res, "Your excel has been uploaded and processing. Please wait."))
}

func (h *ExcelFileHandler) ImportAndUpdate(c *fiber.Ctx) error {
	var (
		ctx     = c.Context()
		request = &dto.UpsertExcelFileRequest{}
	)

	id, err := c.ParamsInt("id")
	if err != nil {
		log.Error().Err(err).Msg("handler::ExcelFileHandler-ImportAndUpdate - Invalid id")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid id"))
	}

	userId, ok := c.Locals("user_id").(int64)
	if !ok {
		log.Error().Msg("handler::ExcelFileHandler-ImportAndUpdate - Unauthorized")
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized"))
	}

	file, err := c.FormFile("file")
	if err != nil {
		log.Error().Err(err).Msg("handler::ExcelFileHandler-ImportAndUpdate - Error while getting file")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("error while getting file"))
	}

	request.UserId = userId
	request.File = file

	res, err := h.service.ImportAndUpdate(ctx, int64(id), request)
	if err != nil {
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(res, "Your excel has been uploaded and processing. Please wait."))
}

func (h *ExcelFileHandler) ExcelManagementList(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.ExcelFileListRequest{}
		validatorAdapter = adapter.Adapters.Validator
		data             = make(map[string]interface{})
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::ExcelFileHandler-ExcelManagementList - Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err.Error()))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		code, errs := errmsg.Errors(err, req)
		log.Error().Err(err).Msg("handler::ExcelFileHandler-ExcelManagementList - Error while validating request")
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	excelFiles, meta, err := h.service.ExcelFileList(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::ExcelFileHandler-ExcelManagementList - Error while getting all excel file list")
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	data["items"] = excelFiles
	data["meta"] = meta

	return c.Status(fiber.StatusOK).JSON(response.Success(data, ""))
}

func (h *ExcelFileHandler) ExcelManagementDetail(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid id"))
	}

	data, err := h.service.ExcelFileDetail(ctx, int64(id))
	if err != nil {
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(data, ""))
}

func (h *ExcelFileHandler) ExcelManagementDelete(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
	)

	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid id"))
	}

	err = h.service.DeleteExcelFile(ctx, int64(id))
	if err != nil {
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(nil, ""))
}
