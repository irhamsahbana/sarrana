package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	pkg "codebase-app/pkg"
	"context"
	"time"

	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (r *AuthRepository) UpdateIsCreatedOnRFQ(ctx context.Context, req *dto.RegisterRequest, userId int64, userUlid string) (*domain.EmailVerificationToken, error) {
	tokenConfirmationExp := time.Now().UTC().Add(time.Hour * 24)
	confirmationKeyByte, err := bcrypt.GenerateFromPassword([]byte("something random"), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdateIsCreatedOnRFQ - Error while generating confirmation key")
		return nil, err
	}

	hashedPassword, err := pkg.HashPassword(req.Password)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdateIsCreatedOnRFQ - Error while hashing password")
		return nil, err
	}

	var (
		confirmationKey = string(confirmationKeyByte)
	)

	// create transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdateIsCreatedOnRFQ - Error while starting transaction")
		return nil, err
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			log.Warn().Err(err).Msg("repository::AuthRepository-UpdateIsCreatedOnRFQ - Error while rolling back transaction")
		}
	}()

	// update user
	query := `
	UPDATE
		users
	SET
		is_created_on_rfq = false,
		updated_at = NOW(),
		first_name = $2,
		last_name = $3,
		password = $4
	WHERE
		ulid = $1
`

	_, err = tx.ExecContext(ctx, query,
		userUlid,
		req.FirstName,
		req.LastName,
		hashedPassword,
	)

	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdateIsCreatedOnRFQ - Error while updating is_created_on_rfq")
		return nil, err
	}

	// update company name
	query = `
		UPDATE
			companies
		SET
			name = $2
		WHERE
			user_id = $1
	`

	_, err = tx.ExecContext(ctx, query, userId, req.CompanyName)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdateIsCreatedOnRFQ - Error while updating company name")
		return nil, err
	}

	// insert email verification token
	query = `
		INSERT INTO
			email_verification_tokens (
				user_id,
				token,
				expiration_date
			)
		VALUES ($1, $2, $3)
	`

	tokenStr := "key=" + userUlid + "&confirmation_key=" + confirmationKey

	_, err = tx.ExecContext(ctx, query, userId, tokenStr, tokenConfirmationExp)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdateIsCreatedOnRFQ - Error while inserting email verification token")
		return nil, err
	}

	token := &domain.EmailVerificationToken{}

	// get email verification token
	query = "SELECT * FROM email_verification_tokens WHERE user_id = $1 ORDER BY expiration_date DESC LIMIT 1"
	err = tx.GetContext(ctx, token, query, userId)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdateIsCreatedOnRFQ - Error while getting email verification token")
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdateIsCreatedOnRFQ - Error while committing transaction")
		return nil, err
	}

	return token, nil
}
