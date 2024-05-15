package handler

import (
	"codebase-app/internal/core/ports"
)

type ProductInquiryHandler struct {
	service ports.ProductInquiryService
}

func NewProductInquiryHandler(service ports.ProductInquiryService) *ProductInquiryHandler {
	return &ProductInquiryHandler{service}
}
