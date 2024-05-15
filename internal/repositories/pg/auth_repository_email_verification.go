package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

func (r *AuthRepository) EmailVerification(ctx context.Context, req *dto.EmailVerificationRequest) error {
	var (
		user              = &domain.User{}
		verificationToken = &domain.EmailVerificationToken{}
		userUlid          string
	)

	// token is in the format of key=ulid&confirmation_key=confirmation_key
	tokenParts := strings.Split(req.Token, "&")
	if len(tokenParts) != 2 {
		log.Error().Msg("repository::AuthRepository-VerifyEmail - Invalid token format")
		return errmsg.ErrNotFound
	}

	// get ulid
	ulidParts := strings.Split(tokenParts[0], "=")
	if len(ulidParts) != 2 {
		log.Error().Msg("repository::AuthRepository-VerifyEmail - Invalid token format")
		return errmsg.ErrNotFound
	}

	userUlid = ulidParts[1]

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-VerifyEmail - Error while starting transaction")
		return errmsg.ErrNotFound
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Error().Err(err).Msg("repository::AuthRepository-VerifyEmail - Error while rolling back transaction")
		}
	}()

	// Get email verification token
	err = tx.Get(verificationToken, "SELECT * FROM email_verification_tokens WHERE token = $1", req.Token)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-VerifyEmail - Error while getting email verification token")
		return errmsg.ErrNotFound
	}

	// Get user
	err = tx.Get(user, "SELECT * FROM users WHERE ulid = $1", userUlid)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-VerifyEmail - Error while getting user")
		return errmsg.ErrNotFound
	}

	if verificationToken.ExpirationDate.Before(time.Now().UTC()) {
		log.Error().Msg("repository::AuthRepository-VerifyEmail - Token is expired")
		return errmsg.ErrBadRequest
	}

	// update user
	_, err = tx.Exec("UPDATE users SET email_verified_at = $1 WHERE id = $2", time.Now().UTC(), user.Id)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-VerifyEmail - Error while updating user")
		return errmsg.ErrNotFound
	}

	// delete token
	_, err = tx.Exec("DELETE FROM email_verification_tokens WHERE token = $1", req.Token)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-VerifyEmail - Error while deleting token")
		return errmsg.ErrInternalServer
	}

	// Commit the transaction if everything is successful
	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-VerifyEmail - Error while committing transaction")
		return errmsg.ErrInternalServer
	}

	return nil
}
