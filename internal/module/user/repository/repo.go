package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/ports"
	"context"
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

func (u *userRepo) UpdateInterest(ctx context.Context, req *dto.UpdateInterestRequest) error {
	// start transaction
	tx, err := u.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-UpdateInterest Error while starting transaction")
		return err
	}
	defer tx.Rollback()

	query := `
		DELETE FROM users_tags
		WHERE user_id = $1
	`

	_, err = tx.ExecContext(ctx, query, req.UserId)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-UpdateInterest Error while deleting user tags")
		return err
	}

	query = `
		INSERT INTO users_tags (
			id,
			user_id,
			tag_id
		)
		VALUES (:id, :user_id, :tag_id)
	`

	// Create a map to hold the parameter values
	params := make([]map[string]any, len(req.Interests))
	for i, tagId := range req.Interests {
		params[i] = map[string]any{
			"id":      ulid.Make().String(),
			"user_id": req.UserId,
			"tag_id":  tagId,
		}
	}

	// Bulk insert
	_, err = tx.NamedExecContext(ctx, query, params)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-UpdateInterest Error while inserting user tags")
		return err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-UpdateInterest Error while committing transaction")
		return err
	}

	return nil
}
