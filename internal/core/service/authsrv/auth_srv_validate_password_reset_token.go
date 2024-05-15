package authsrv

import "context"

func (s *AuthService) ValidatePasswordResetToken(ctx context.Context, token string) error {
	return s.repo.ValidatePasswordResetToken(ctx, token)
}
