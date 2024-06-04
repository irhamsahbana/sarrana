package handler

import (
	"codebase-app/internal/module/region/dto"
	"codebase-app/internal/module/region/ports"
	"codebase-app/internal/module/region/repository"
	"codebase-app/internal/module/region/service"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type Region struct {
	service ports.RegionService
}

func NewRegionHandler() *Region {
	handler := &Region{}

	repo := repository.NewRegionRepo()
	service := service.NewRegionService(repo)

	handler.service = service

	return handler
}

func (h *Region) Register(router fiber.Router) {
	region := router.Group("/region")

	region.Get("/timezones", h.listTimezones)
	region.Get("/:country_id/states", h.listStates)
	region.Get("/:state_id/cities", h.listCities)
}

func (h *Region) listStates(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.ListStatesRequest{}
	)

	req.CountryId = c.Params("country_id")

	data, err := h.service.ListStates(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(data, ""))
}

func (h *Region) listCities(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.ListCitiesRequest{}
	)

	req.StateId = c.Params("state_id")

	data, err := h.service.ListCities(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(data, ""))
}

func (h *Region) listTimezones(c *fiber.Ctx) error {
	var (
		ctx = c.Context()
		req = &dto.ListTimezonesRequest{}
	)

	data, err := h.service.ListTimezones(ctx, req)
	if err != nil {
		code, errs := errmsg.Errors[error](err)
		return c.Status(code).JSON(response.Error(errs))
	}

	return c.JSON(response.Success(data, ""))
}
