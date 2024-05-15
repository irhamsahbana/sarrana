package ports

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
)

type ProductInquiryService interface {
	CreateProductInquiry(ctx context.Context, req *dto.ProductInquiryRequest) (*dto.ProductInquiryResponse, error)
	CreateRFQ(ctx context.Context, req *dto.RFQrequest) (*dto.RFQResponse, error)
	GetHotProducts(ctx context.Context, req *dto.HotProductInquiryRequest) ([]*dto.HotProductInquiryResponse, error)

	AdminProductInquiryList(ctx context.Context, req *dto.AdminProductInquiryListRequest) ([]*dto.AdminProductInquiryListResponse, *dto.Meta, error)
	AdminProductInquiryDetail(ctx context.Context, ProductInquiryUlid string) (*dto.AdminProductInquiryDetailResponse, error)
	AdminProductInquiryTakeAction(ctx context.Context, req *dto.AdminProductInquiryTakeActionRequest) error
}

type ProductInquiryRepository interface {
	CreateProductInquiry(ctx context.Context, req *dto.ProductInquiryRequest) (*domain.ProductInquiry, *domain.Product, *domain.User, error)
	GetHotProducts(ctx context.Context, req *dto.HotProductInquiryRequest) ([]*domain.Product, error)

	AdminProductInquiryList(ctx context.Context, req *dto.AdminProductInquiryListRequest) ([]*domain.ProductInquiryWithProductAndUser, *dto.Meta, error)
	AdminProductInquiryDetail(ctx context.Context, ProductInquiryUlid string) (*domain.ProductInquiryDetail, error)
	AdminProductInquiryTakeAction(ctx context.Context, req *dto.AdminProductInquiryTakeActionRequest) error
}
