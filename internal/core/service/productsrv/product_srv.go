package productsrv

import (
	"codebase-app/internal/core/ports"
)

type ProductService struct {
	repo ports.ProductRepository
}

func NewProductService(productRepository ports.ProductRepository) ports.ProductService {
	return &ProductService{
		repo: productRepository,
	}
}
