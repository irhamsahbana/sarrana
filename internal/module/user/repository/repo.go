package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

type userRepo struct {
	db             *sqlx.DB
	emailPublisher jetstream.Publisher
}

func NewUserRepo() ports.UserRepository {
	return &userRepo{
		db:             adapter.Adapters.CrownersPostgres,
		emailPublisher: adapter.Adapters.EmailPublisher,
	}
}

func (r *userRepo) ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) (domain.ResendEmailVerificationResult, error) {
	var (
		tokenId = ulid.Make().String()
		userId  = req.UserId
		user    = domain.User{}
		result  = domain.ResendEmailVerificationResult{}
	)

	query := `
		SELECT
			email
		FROM users
		WHERE
			id = $1
	`

	err := r.db.GetContext(ctx, &user, query, userId)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-ResendEmailVerification Error while fetching user")
		return result, err
	}

	confirmationKeyBytes, err := bcrypt.GenerateFromPassword([]byte(user.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-ResendEmailVerification Error while generating confirmation key")
		return result, err
	}

	var (
		confirmationKey      = string(confirmationKeyBytes)
		tokenConfirmationExp = time.Now().UTC().Add(time.Hour * 24 * 5)
		tokenBody            = "key=" + userId + "&confirmation_key=" + confirmationKey

		token = domain.EmailVerificationToken{
			Id:             tokenId,
			UserId:         userId,
			Token:          tokenBody,
			ExpirationDate: tokenConfirmationExp,
		}
	)

	query = `
		INSERT INTO email_verification_tokens (
			id,
			user_id,
			token,,
			expiration_date
		)
		VALUES (:id, :user_id, :token, :expiration_date)
	`

	_, err = r.db.NamedExecContext(ctx, query, token)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-ResendEmailVerification Error while inserting token")
		return result, err
	}

	result = domain.ResendEmailVerificationResult{
		Email: user.Email,
		Token: tokenBody,
	}

	return result, nil
}

func (r *userRepo) ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) (domain.ForgotPasswordResult, error) {
	var (
		tokenId = ulid.Make().String()
		user    = domain.User{}
		result  = domain.ForgotPasswordResult{}
	)

	query := `
		SELECT
			id,
			email
		FROM users
		WHERE
			email = $1
	`

	err := r.db.GetContext(ctx, &user, query, req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return result, nil
		}
		log.Error().Err(err).Msg("repository::userRepo-ForgotPassword Error while fetching user")
		return result, err
	}

	confirmationKeyBytes, err := bcrypt.GenerateFromPassword([]byte(user.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-ForgotPassword Error while generating confirmation key")
		return result, err
	}

	var (
		confirmationKey = string(confirmationKeyBytes)
		tokenBody       = "key=" + user.Id + "&confirmation_key=" + confirmationKey
	)

	token := domain.PasswordResetToken{
		Id:             tokenId,
		UserId:         user.Id,
		Token:          tokenBody,
		ExpirationDate: time.Now().UTC().Add(time.Hour * 24 * 5),
	}

	query = `
		INSERT INTO password_reset_tokens (
			id,
			user_id,
			token,
			expiration_date
		)
		VALUES (:id, :user_id, :token, :expiration_date)
	`

	_, err = r.db.NamedExecContext(ctx, query, token)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-ForgotPassword Error while inserting token")
		return result, err
	}

	result.Email = user.Email
	result.Token = tokenBody

	return result, nil
}

func (r *userRepo) ValidateResetPasswordToken(ctx context.Context, req *dto.ValidateResetPasswordTokenRequest) error {
	var (
		token = domain.PasswordResetToken{}
	)

	query := `
		SELECT *
		FROM password_reset_tokens
		WHERE
			token = $1
	`

	err := r.db.GetContext(ctx, &token, query, req.Token)
	if err != nil {
		if err == sql.ErrNoRows {
			return errmsg.NewHttpErrors(400, "token", "invalid token.")
		}
		log.Error().Err(err).Msg("repository::userRepo-ValidateResetPasswordToken Error while fetching token")
		return err
	}

	if time.Now().UTC().After(token.ExpirationDate) {
		return errmsg.NewHttpErrors(400, "token", "token expired.")
	}

	return nil
}
