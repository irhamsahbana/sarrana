package handler

import (
	"codebase-app/internal/adapter"
	m "codebase-app/internal/middleware"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func (h *User) updateInterest(c *fiber.Ctx) error {
	var (
		req = &dto.UpdateInterestRequest{}
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Msg("handler::User-updateInterest failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Msg("handler::User-updateInterest failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateInterest(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *User) updateProfile(c *fiber.Ctx) error {
	var (
		req = &dto.UpdateProfileRequest{}
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Msg("handler::User-updateProfile failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("request", req).Msg("handler::User-updateProfile failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateProfile(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your profile has been updated"))
}

func (h *User) updateEmail(c *fiber.Ctx) error {
	var (
		req = &dto.UpdateEmailRequest{}
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updateEmail failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updateEmail failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateEmail(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your email has been updated, please verify your email"))
}

func (h *User) updatePhone(c *fiber.Ctx) error {
	var (
		req = &dto.UpdatePhoneRequest{}
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(&req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updatePhone failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updatePhone failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdatePhoneNumber(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your phone number has been updated, please verify your phone number"))
}

func (h *User) updateBusinessPhone(c *fiber.Ctx) error {
	var (
		req = new(dto.UpdatePhoneRequest)
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updateBusinessPhone failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updateBusinessPhone failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	if err := h.service.UpdateBusinessPhoneNumber(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, "Your phone number has been updated, please verify your phone number"))
}

func (h *User) deleteBusinessPhone(c *fiber.Ctx) error {
	var (
		req = new(dto.DeletePhoneRequest)
		l   = m.GetLocals(c)
	)

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()

	if err := h.service.DeleteBusinessPhoneNumber(c.Context(), req); err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(nil, ""))
}

func (h *User) updateProfilePicture(c *fiber.Ctx) error {
	var (
		req = &dto.UpdateProfilePicRequest{}
		v   = adapter.Adapters.Validator
		l   = m.GetLocals(c)
	)

	profilePic, err := c.FormFile("profile_picture")
	if err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updateProfilePicture failed to parse request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	req.UserId = l.GetUserId()
	req.Role = l.GetRole()
	req.ProfilePic = profilePic

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::User-updateProfilePicture failed to validate request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	data, err := h.service.UpdateProfilePicture(c.Context(), req)
	if err != nil {
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(data, "Your profile picture has been updated"))
}
