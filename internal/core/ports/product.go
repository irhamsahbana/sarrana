package ports

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
)

type ProductService interface {
	GetAllProductList(ctx context.Context, req *dto.ProductListRequest) ([]*dto.ProductListResponse, *dto.Meta, error)
	GetProductDetail(ctx context.Context, req *dto.ProductDetailRequest) (*dto.ProductDetailResponse, error)
	GetProductSuggestion(ctx context.Context, req *dto.ProductSuggestionRequest) ([]*dto.ProductSuggestionResponse, error)

	AdminProductList(ctx context.Context, req *dto.AdminProductListRequest) ([]*dto.AdminProductListResponse, *dto.Meta, error)
	AdminProductDetail(ctx context.Context, req *dto.AdminProductDetailRequest) (*dto.AdminProductDetailResponse, error)
	AdminDeleteProduct(ctx context.Context, req *dto.AdminDeleteProductRequest) error
	AdminCreateProduct(ctx context.Context, req *dto.AdminCreateProductRequest) (*dto.AdminCreateProductResponse, error)
	AdminUpdateProduct(ctx context.Context, req *dto.AdminUpdateProductRequest) (*dto.AdminUpdateProductResponse, error)
}

type ProductRepository interface {
	FindAllList(ctx context.Context, req *dto.ProductListRequest) ([]*domain.Product, *dto.Meta, error)
	FindProductDetail(ctx context.Context, req *dto.ProductDetailRequest) (*domain.Product, error)
	FindProductSuggestion(ctx context.Context, req *dto.ProductSuggestionRequest) ([]*domain.Product, error)

	AdminProductList(ctx context.Context, req *dto.AdminProductListRequest) ([]*domain.Product, *dto.Meta, error)
	AdminProductDetail(ctx context.Context, req *dto.AdminProductDetailRequest) (*domain.Product, error)
	AdminDeleteProduct(ctx context.Context, req *dto.AdminDeleteProductRequest) error
	AdminCreateProduct(ctx context.Context, req *dto.AdminCreateProductRequest) (*domain.Product, error)
	AdminUpdateProduct(ctx context.Context, req *dto.AdminUpdateProductRequest) (*domain.Product, error)
}
