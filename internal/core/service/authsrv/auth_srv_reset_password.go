package authsrv

import "context"

func (s *AuthService) ResetPassword(ctx context.Context, token string, password string) error {
	return s.repo.ResetPassword(ctx, token, password)
}
