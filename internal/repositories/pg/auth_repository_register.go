package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	pkg "codebase-app/pkg"
	"context"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (r *AuthRepository) Register(ctx context.Context, req *dto.RegisterRequest) (user *domain.User, token *domain.EmailVerificationToken, err error) {
	tokenConfirmationExp := time.Now().UTC().Add(time.Hour * 24)
	confirmationKeyByte, err := bcrypt.GenerateFromPassword([]byte(req.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-Register - Error while generating confirmation key")
		return nil, nil, err
	}

	var (
		userId   int64
		userUlid = ulid.Make().String()

		confirmationKey = string(confirmationKeyByte)
		query           string
		args            []interface{} = make([]interface{}, 0)
	)

	hashedPassword, err := pkg.HashPassword(req.Password)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-Create - Error while hashing password")
		return nil, nil, err
	}

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-Create - Error while starting transaction")
		return nil, nil, err
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Warn().Err(err).Msg("repository::AuthRepository-Create - Error while rolling back transaction")
		}
	}()

	query = `
		INSERT INTO
			users (
				ulid,
				role_id,
				first_name,
				last_name,
				email,
				password,
				subscribe_newsletter,
				is_created_on_rfq
			)
		VALUES (
			$1,
			(SELECT id FROM roles WHERE name = 'client' LIMIT 1),
			$2,
			$3,
			$4,
			$5,
			$6,
			$7
			) RETURNING id`

	args = append(args,
		userUlid,
		req.FirstName,
		req.LastName,
		req.Email,
		hashedPassword,
		req.SubscribeNewsletter,
		req.IsCreatedOnRFQ,
	)

	if err = tx.QueryRow(query, args...).Scan(&userId); err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-Create - Error while inserting user")
		return nil, nil, err
	}

	// company
	query = `
		INSERT INTO
			companies (
				ulid,
				user_id,
				name
			)
		VALUES ($1, $2, $3)`
	if _, err = tx.ExecContext(ctx, query, ulid.Make().String(), userId, req.CompanyName); err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-Create - Error while inserting company")
		return nil, nil, err
	}

	// email verification
	query = `
		INSERT INTO
			email_verification_tokens (
				user_id,
				token,
				expiration_date
			)
		VALUES ($1, $2, $3)`
	if _, err = tx.ExecContext(ctx,
		query,
		userId,
		"key="+userUlid+"&confirmation_key="+confirmationKey,
		tokenConfirmationExp,
	); err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-Create - Error while inserting email verification token")
		return nil, nil, err

	}

	user = &domain.User{}
	token = &domain.EmailVerificationToken{}

	// Get user
	if err = tx.GetContext(ctx, user, "SELECT * FROM users WHERE id = $1", userId); err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-Create - Error while getting user")
		return nil, nil, err
	}

	// Get email verification token
	query = "SELECT * FROM email_verification_tokens WHERE user_id = $1 ORDER BY expiration_date DESC LIMIT 1"
	if err = tx.GetContext(ctx, token, query, userId); err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-Create - Error while getting email verification token")
		return nil, nil, err
	}

	// Commit the transaction if everything is successful
	if err = tx.Commit(); err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-Create - Error while committing transaction")
		return nil, nil, err

	}

	return user, token, nil
}
