package authsrv

import (
	"codebase-app/internal/core/dto"
	"context"
)

func (s *AuthService) EmailVerification(ctx context.Context, req *dto.EmailVerificationRequest) error {
	return s.repo.EmailVerification(ctx, req)
}
