package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/pkg/errmsg"
	"context"
	"time"

	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (r *AuthRepository) SendForgotPassword(ctx context.Context, email string) (*domain.User, *domain.PasswordResetToken, error) {
	var (
		user  = &domain.User{}
		token = &domain.PasswordResetToken{}
	)

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-SendForgotPassword - Error while starting transaction")
		return nil, nil, errmsg.ErrNotFound
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Error().Err(err).Msg("repository::AuthRepository-SendForgotPassword - Error while rolling back transaction")
		}
	}()

	// Get user
	if err := tx.Get(user, "SELECT * FROM users WHERE email = $1", email); err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-SendForgotPassword - Error while getting user")
		return nil, nil, errmsg.ErrNotFound
	}

	tokenExpiration := time.Now().UTC().Add(time.Hour * 24)
	confirmationKeyByte, err := bcrypt.GenerateFromPassword([]byte(user.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-SendForgotPassword - Error while generating confirmation key")
		return nil, nil, errmsg.ErrInternalServer
	}

	token.UserId = user.Id
	token.ExpirationDate = tokenExpiration
	token.Token = "key=" + user.Ulid + "&confirmation_key=" + string(confirmationKeyByte)

	// insert forgot password token
	_, err = tx.NamedExec("INSERT INTO password_reset_tokens (user_id, token, expiration_date) VALUES (:user_id, :token, :expiration_date)", token)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-SendForgotPassword - Error while inserting forgot password token")
		return nil, nil, errmsg.ErrInternalServer
	}

	// Commit the transaction if everything is successful
	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-SendForgotPassword - Error while committing transaction")
		return nil, nil, errmsg.ErrInternalServer
	}

	return user, token, nil
}
