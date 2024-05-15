package pg

import (
	"context"

	"github.com/rs/zerolog/log"
)

func (r *AuthRepository) UpdatePassword(ctx context.Context, userId int64, newPassword string) error {
	query := `
		UPDATE
			users
		SET
			password = $1
		WHERE
			id = $2
	`
	_, err := r.db.Exec(query, newPassword, userId)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdatePassword - Error while updating password")
		return err
	}

	return nil
}
