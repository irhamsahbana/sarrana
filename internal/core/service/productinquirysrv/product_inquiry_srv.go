package productinquirysrv

import (
	"codebase-app/internal/core/ports"
)

type ProductInquiryService struct {
	repo      ports.ProductInquiryRepository
	authRepo  ports.AuthRepository
	eventRepo ports.EventRepository
}

func NewProductInquiryService(r ports.ProductInquiryRepository, ev ports.EventRepository, a ports.AuthRepository) ports.ProductInquiryService {
	return &ProductInquiryService{
		repo:      r,
		eventRepo: ev,
		authRepo:  a,
	}
}
