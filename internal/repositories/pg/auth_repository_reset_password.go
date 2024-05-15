package pg

import (
	"codebase-app/internal/core/domain"
	pkg "codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

func (r *AuthRepository) ResetPassword(ctx context.Context, token string, password string) error {
	var (
		tokenDB = &domain.PasswordResetToken{}
	)

	hashedPassword, err := pkg.HashPassword(password)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResetPassword - Error while hashing password")
		return err
	}

	tokenParts := strings.Split(token, "&")
	if len(tokenParts) != 2 {
		log.Error().Msg("repository::AuthRepository-ResetPassword - Invalid token format")
		return errmsg.ErrNotFound
	}

	ulidParts := strings.Split(tokenParts[0], "=")
	if len(ulidParts) != 2 {
		log.Error().Msg("repository::AuthRepository-ResetPassword - Invalid token format")
		return errmsg.ErrNotFound
	}

	userUlid := ulidParts[1]

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResetPassword - Error while starting transaction")
		return err
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Error().Err(err).Msg("repository::AuthRepository-ResetPassword - Error while rolling back transaction")
		}
	}()

	query := `
		SELECT
			*
		FROM
			password_reset_tokens
		WHERE
			token = $1
		AND
			expiration_date > $2
	`

	err = tx.Get(tokenDB, query, token, time.Now().UTC())
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResetPassword - Error while getting password reset token")
		return errmsg.ErrNotFound
	}

	query = `
		UPDATE
			users
		SET
			password = $1
		WHERE
			ulid = $2
		RETURNING
			id
	`
	var userId int64
	err = tx.QueryRow(query, hashedPassword, userUlid).Scan(&userId)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResetPassword - Error while updating password")
		return err
	}

	// delete token
	query = `
		DELETE FROM
			password_reset_tokens
		WHERE
			token = $1
	`
	_, err = tx.Exec(query, token)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResetPassword - Error while deleting token")
		return err
	}

	// commit transaction
	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResetPassword - Error while committing transaction")
		return err
	}

	return nil
}
