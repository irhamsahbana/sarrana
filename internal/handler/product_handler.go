package handler

import (
	"codebase-app/internal/core/ports"
)

type ProductHandler struct {
	service ports.ProductService
}

func NewProductHandler(s ports.ProductService) *ProductHandler {
	return &ProductHandler{
		service: s,
	}
}
