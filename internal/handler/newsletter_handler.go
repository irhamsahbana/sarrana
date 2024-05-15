package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type NewsletterHandler struct {
	service ports.NewsletterService
}

func NewNewsletterHandler(s ports.NewsletterService) *NewsletterHandler {
	return &NewsletterHandler{s}
}

func (h *NewsletterHandler) CreateNewsletter(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		validatorAdapter = adapter.Adapters.Validator
		req              = &dto.CreateNewsletterRequest{}
	)
	req.Img = nil

	userId, ok := c.Locals("user_id").(int64)
	if !ok {
		log.Error().Msg("handler::ExcelFileHandler-ImportAndUpdate - Unauthorized")
		return c.Status(fiber.StatusUnauthorized).JSON(response.Error("Unauthorized"))
	}
	req.UserId = userId

	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-CreateNewsletter - Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	img, err := c.FormFile("img")
	if err != nil {
		if err.Error() != "there is no uploaded file associated with the given key" {
			log.Error().Err(err).Msg("handler::NewsletterHandler-CreateNewsletter - Error while getting file")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error("Error while getting file"))
		}
	}

	if img != nil {
		// size only 500KB and only accept image
		if img.Size > 512*1024 {
			err = errmsg.NewHttpErrors(fiber.StatusRequestEntityTooLarge, "img", "image size too large, Max 500KB.")
			code, errs := errmsg.Errors[error](err)
			return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
		}

		// check file type, only accept image
		contentType := img.Header.Get("Content-Type")
		if !strings.Contains(contentType, "image") {
			err = errmsg.NewHttpErrors(fiber.StatusBadRequest, "img", "file must be an image.")
			code, errs := errmsg.Errors[error](err)
			return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
		}

		req.Img = img
	}

	res, err := h.service.CreateNewsletter(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-CreateNewsletter - Error while creating newsletter")
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.Status(fiber.StatusCreated).JSON(response.Success(res, ""))
}

func (h *NewsletterHandler) UpdateNewsletter(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		validatorAdapter = adapter.Adapters.Validator
		req              = &dto.UpdateNewsletterRequest{}
	)
	req.Img = nil

	id, err := c.ParamsInt("id")
	if err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-UpdateNewsletter - Error while getting id")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}
	req.Id = int64(id)

	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-UpdateNewsletter - Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	img, err := c.FormFile("img")
	if err != nil {
		if err.Error() != "there is no uploaded file associated with the given key" {
			log.Error().Err(err).Msg("handler::NewsletterHandler-UpdateNewsletter - Error while getting file")
			return c.Status(fiber.StatusBadRequest).JSON(response.Error("Error while getting file"))
		}
	}

	if img != nil {
		// size only 500KB and only accept image
		if img.Size > 512*1024 {
			err = errmsg.NewHttpErrors(fiber.StatusRequestEntityTooLarge, "img", "image size too large, Max 500KB.")
			code, errs := errmsg.Errors[error](err)
			return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
		}

		// check file type, only accept image
		contentType := img.Header.Get("Content-Type")
		if !strings.Contains(contentType, "image") {
			err = errmsg.NewHttpErrors(fiber.StatusBadRequest, "img", "file must be an image.")
			code, errs := errmsg.Errors[error](err)
			return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
		}

		req.Img = img
	}

	res, err := h.service.UpdateNewsletter(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-UpdateNewsletter - Error while updating newsletter")
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *NewsletterHandler) NewsletterList(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.NewsletterListRequest{}
		validatorAdapter = adapter.Adapters.Validator
		data             = make(map[string]interface{})
	)

	if err := c.QueryParser(req); err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-NewsletterList - Error while parsing query")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-NewsletterList - Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	res, meta, err := h.service.NewsletterList(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-NewsletterList - Error while getting newsletter list")
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	data["items"] = res
	data["meta"] = meta

	return c.JSON(response.Success(data, ""))
}

func (h *NewsletterHandler) NewsletterDetail(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.NewsletterDetailRequest{}
	)

	id, err := c.ParamsInt("id")
	if err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-NewsletterDetail - Error while getting id")
		err = errmsg.NewHttpErrors(fiber.StatusBadRequest, "id", "id must be a number.")
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	req.Id = int64(id)

	res, err := h.service.NewsletterDetail(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-NewsletterDetail - Error while getting newsletter detail")
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.JSON(response.Success(res, ""))
}

func (h *NewsletterHandler) DeleteNewsletter(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.DeleteNewsletterRequest{}
	)

	id, err := c.ParamsInt("id")
	if err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-DeleteNewsletter - Error while getting id")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Error while getting id"))
	}

	req.Id = int64(id)

	err = h.service.DeleteNewsletter(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-DeleteNewsletter - Error while deleting newsletter")
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *NewsletterHandler) SendNewsletter(c *fiber.Ctx) error {
	var (
		ctx              = c.Context()
		req              = &dto.SendNewsletterRequest{}
		validatorAdapter = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-SendNewsletter - Error while parsing body")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := validatorAdapter.Validate(req); err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-SendNewsletter - Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	values, err := url.ParseQuery(req.Parameter)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterHandler-SendNewsletter - Error while parsing query")
		err = errmsg.NewHttpErrors(fiber.StatusBadRequest, "parameter", err.Error())
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	switch req.UsersFrom {
	case "leads":
		req.Leads = &dto.SendNewsletterLeadParams{}
		req.Leads.SearchKeyword = values.Get("search_keyword")
		req.Leads.SearchResult = values.Get("search_result")
		req.Leads.UserName = values.Get("user_name")
		req.Leads.UserEmail = values.Get("user_email")

		if err := validatorAdapter.Validate(req.Leads); err != nil {
			log.Error().Err(err).Msg("handler::NewsletterHandler-SendNewsletter - Error while validating request")
			code, errs := errmsg.Errors(err, req.Leads)
			return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
		}
	case "product_inquiries":
		req.ProductInquiries = &dto.SendNewsletterProductInquiryParams{}
		req.ProductInquiries.ActionTaken = values.Get("action_taken")
		req.ProductInquiries.Email = values.Get("email")
		req.ProductInquiries.Manufacturer = values.Get("manufacturer")
		req.ProductInquiries.Name = values.Get("name")

		if err := validatorAdapter.Validate(req.ProductInquiries); err != nil {
			log.Error().Err(err).Msg("handler::NewsletterHandler-SendNewsletter - Error while validating request")
			code, errs := errmsg.Errors(err, req.ProductInquiries)
			return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
		}
	case "users":
		req.Users = &dto.SendNewsletterUserParams{}
		req.Users.Email = values.Get("email")
		req.Users.Name = values.Get("name")
		req.Users.SubscribeNewsletter = values.Get("subscribe_newsletter")

		if err := validatorAdapter.Validate(req.Users); err != nil {
			log.Error().Err(err).Msg("handler::NewsletterHandler-SendNewsletter - Error while validating request")
			code, errs := errmsg.Errors(err, req.Users)
			return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
		}
	}

	err = h.service.SendNewsletter(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::NewsletterHandler-SendNewsletter - Error while sending newsletter")
		code, errs := errmsg.Errors[error](err, nil)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "", nil))
	}

	return c.JSON(response.Success(nil, ""))

}
