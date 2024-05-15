package pg

import (
	"codebase-app/internal/core/domain"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *AuthRepository) ValidatePasswordResetToken(ctx context.Context, token string) error {
	var (
		tokenData = &domain.PasswordResetToken{}
	)

	err := r.db.GetContext(ctx, tokenData, "SELECT * FROM password_reset_tokens WHERE token = $1 AND expiration_date > NOW()", token)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ValidatePasswordResetToken - Error while getting token")
		return err
	}

	return nil
}
