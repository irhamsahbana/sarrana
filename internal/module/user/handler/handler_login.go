package handler

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"
	"context"
	"encoding/json"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/oauth2"
)

func (h *User) login(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.LoginRequest{}
		v   = adapter.Adapters.Validator
	)

	if err := c.BodyParser(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::userHandler-login Error while parsing request")
		return c.Status(fiber.StatusBadRequest).JSON(response.Error(err))
	}

	if err := v.Validate(req); err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("handler::userHandler-login Error while validating request")
		code, errs := errmsg.Errors(err, req)
		return c.Status(code).JSON(response.Error(errs))
	}

	data, err := h.service.Login(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.ErrorsWithMessage(errs, "Invalid credentials."))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(data, ""))
}

func (h *User) socialLogin(c *fiber.Ctx) error {
	provider := c.Params("provider")

	if provider == "google" {
		return h.loginWithGoogle(c)
	}

	return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid provider"))
}

func (h *User) socialLoginCallback(c *fiber.Ctx) error {
	provider := c.Params("provider")

	if provider == "google" {
		return h.loginWithGoogleCallback(c)
	}

	return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid provider"))
}

func (h *User) loginWithGoogle(c *fiber.Ctx) error {
	from := c.Query("from", "/")

	url := googleOauthConfig.AuthCodeURL(from)

	data := map[string]string{
		"url": url,
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(data, ""))
}

func (h *User) loginWithGoogleCallback(c *fiber.Ctx) error {
	var (
		req   = &dto.LoginSocialRequest{}
		state = c.Query("state")
		code  = c.Query("code")
		ctx   = c.Context()
	)

	if state == "" || code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(response.Error("Invalid state or code"))
	}

	token, err := googleOauthConfig.Exchange(ctx, code)
	if err != nil {
		log.Error().Err(err).Msg("handler::User-socialLoginCallback Error exchanging code")
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("failed to exchange code"))
	}

	info, err := fetchingGoogleUserInfo(ctx, token)
	if err != nil {
		log.Error().Err(err).Msg("handler::User-socialLoginCallback Error fetching user info")
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("failed to fetch user info"))
	}

	req.Email = info.Email
	req.Fname = info.GivenName
	req.Lname = info.FamilyName
	req.PicURL = &info.PicURL
	req.Provider = "google"

	data, err := h.service.LoginWithSocial(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("handler::User-socialLoginCallback Error login with social")
		return c.Status(fiber.StatusInternalServerError).JSON(response.Error("failed to login with social"))
	}

	return c.Status(fiber.StatusOK).JSON(response.Success(data, ""))
}

func fetchingGoogleUserInfo(ctx context.Context, token *oauth2.Token) (dto.UserInfoGoogle, error) {
	var (
		info   = dto.UserInfoGoogle{}
		client = googleOauthConfig.Client(ctx, token)
	)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return info, err
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return info, err
	}

	return info, nil
}
