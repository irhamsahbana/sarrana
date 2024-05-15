package productsrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductService) AdminDeleteProduct(ctx context.Context, req *dto.AdminDeleteProductRequest) error {
	if err := s.repo.AdminDeleteProduct(ctx, req); err != nil {
		log.Error().Err(err).Msg("service::ProductService-AdminDeleteProduct - Error while deleting product")
		return err
	}

	return nil
}
