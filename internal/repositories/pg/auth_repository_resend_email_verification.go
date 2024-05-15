package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/pkg/errmsg"
	"context"
	"time"

	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (r *AuthRepository) ResendEmailVerification(ctx context.Context, userId int64) (*domain.User, *domain.EmailVerificationToken, error) {
	var (
		user              = &domain.User{}
		verificationToken = &domain.EmailVerificationToken{}
	)

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResendEmailVerification - Error while starting transaction")
		return nil, nil, errmsg.ErrNotFound
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Error().Err(err).Msg("repository::AuthRepository-ResendEmailVerification - Error while rolling back transaction")
		}
	}()

	// Get user
	err = tx.Get(user, "SELECT * FROM users WHERE id = $1", userId)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResendEmailVerification - Error while getting user")
		return nil, nil, errmsg.ErrNotFound
	}

	tokenConfirmationExp := time.Now().UTC().Add(time.Hour * 24)
	confirmationKeyByte, err := bcrypt.GenerateFromPassword([]byte(user.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResendEmailVerification - Error while generating confirmation key")
		return nil, nil, errmsg.ErrInternalServer
	}

	verificationToken.UserId = user.Id
	verificationToken.ExpirationDate = tokenConfirmationExp
	verificationToken.Token = "key=" + user.Ulid + "&confirmation_key=" + string(confirmationKeyByte)

	// insert email verification token
	_, err = tx.NamedExec("INSERT INTO email_verification_tokens (user_id, token, expiration_date) VALUES (:user_id, :token, :expiration_date)", verificationToken)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResendEmailVerification - Error while inserting email verification token")
		return nil, nil, errmsg.ErrInternalServer
	}

	// Commit the transaction if everything is successful
	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-ResendEmailVerification - Error while committing transaction")
		return nil, nil, errmsg.ErrInternalServer
	}

	return user, verificationToken, nil
}
