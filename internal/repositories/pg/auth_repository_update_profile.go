package pg

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *AuthRepository) UpdateProfile(ctx context.Context, UserId int64, isEmailDifferent bool, req *dto.UpdateProfileRequest) error {
	query := `
		UPDATE
			users
		SET
			first_name = $1,
			last_name = $2,
			email = $3
		WHERE
			id = $4
	`
	if isEmailDifferent {
		query = `
			UPDATE
				users
			SET
				first_name = $1,
				last_name = $2,
				email = $3,
				email_verified_at = NULL
			WHERE
				id = $4
		`
	}

	_, err := r.db.Exec(query, req.FirstName, req.LastName, req.Email, UserId)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdateProfile - Error while updating profile")
		return err
	}

	return nil
}
