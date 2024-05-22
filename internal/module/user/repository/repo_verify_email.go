package repository

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

func (r *userRepo) VerifyEmail(ctx context.Context, req *dto.EmailVerificationRequest) error {
	var (
		tokenParts = strings.Split(req.Token, "&")
		user       = domain.User{}
		tokenInDB  = domain.EmailVerificationToken{}
	)

	if len(tokenParts) != 2 {
		log.Warn().Msg("repository::userRepo-VerifyEmail Invalid token")
		return errmsg.NewHttpErrors(400, "token", "invalid token.")
	}

	ulidParts := strings.Split(tokenParts[0], "=")
	if len(ulidParts) != 2 {
		log.Warn().Msg("repository::userRepo-VerifyEmail Invalid token")
		return errmsg.NewHttpErrors(400, "token", "invalid token.")
	}

	userId := ulidParts[1]

	query := `
		SELECT
			id,
			user_id,
			token,
			expiration_date
		FROM
			email_verification_tokens
		WHERE
			token = $1
	`

	err := r.db.GetContext(ctx, &tokenInDB, query, req.Token)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Msg("repository::userRepo-VerifyEmail Invalid token")
			return errmsg.NewHttpErrors(400, "token", "invalid token.")
		}
		log.Error().Err(err).Msg("repository::userRepo-VerifyEmail Error while executing query")
		return err
	}

	query = `
		SELECT *
		FROM users
		WHERE id = $1
	`

	err = r.db.GetContext(ctx, &user, query, userId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Msg("repository::userRepo-VerifyEmail Invalid token")
			return errmsg.NewHttpErrors(400, "token", "invalid token.")
		}
		log.Error().Err(err).Msg("repository::userRepo-VerifyEmail Error while executing query")
		return err
	}

	if user.EmailVerifiedAt != nil {
		log.Warn().Msg("repository::userRepo-VerifyEmail Email already verified")
		return errmsg.NewHttpErrors(400, "email", "email already verified.")
	}

	if tokenInDB.ExpirationDate.Before(time.Now().UTC()) {
		log.Warn().Msg("repository::userRepo-VerifyEmail Token expired")
		return errmsg.NewHttpErrors(400, "token", "token expired.")
	}

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-VerifyEmail Error while starting transaction")
		return err
	}
	defer tx.Rollback()

	query = `
		UPDATE
			users
		SET
			email_verified_at = NOW()
		WHERE
			id = $1
	`

	_, err = tx.ExecContext(ctx, query, userId)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-VerifyEmail Error while executing query")
		return err
	}

	query = `
		DELETE FROM
			email_verification_tokens
		WHERE
			token = $1
	`

	_, err = tx.ExecContext(ctx, query, req.Token)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-VerifyEmail Error while executing query")
		return err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-VerifyEmail Error while committing transaction")
		return err
	}

	return nil
}
