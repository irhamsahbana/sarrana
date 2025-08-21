package repository

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"encoding/base64"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (r *userRepo) VerifyEmail(ctx context.Context, req *dto.EmailVerificationRequest) error {
	var (
		err        error
		tokenParts = strings.Split(req.Token, "&")
		user       = domain.User{}
		tokenInDB  = domain.EmailVerificationToken{}
	)

	if len(tokenParts) != 2 {
		log.Warn().Any("payload", req).Msg("repo::VerifyEmail - Invalid token")
		return errmsg.NewHttpErrors(400, errmsg.WithMessage("Your token is invalid or expired, please request new email verification token"))
	}

	ulidParts := strings.Split(tokenParts[0], "=")
	if len(ulidParts) != 2 {
		log.Warn().Any("payload", req).Msg("repo::VerifyEmail - Invalid token")
		return errmsg.NewHttpErrors(400, errmsg.WithMessage("Your token is invalid or expired, please request new email verification token"))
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

	err = r.db.GetContext(ctx, &tokenInDB, query, req.Token)
	if err != nil {
		if err == sql.ErrNoRows {
			err = nil
			log.Warn().Any("payload", req).Msg("repo::VerifyEmail - Invalid token")
			return errmsg.NewHttpErrors(400, errmsg.WithMessage("Your token is invalid or expired, please request new email verification token"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::VerifyEmail - Error while executing query")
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
			err = nil
			log.Warn().Msg("repo::VerifyEmail - Invalid token")
			return errmsg.NewHttpErrors(400, errmsg.WithMessage("Your token is invalid or expired, please request new email verification token"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::VerifyEmail - Error while executing query")
		return err
	}

	if user.EmailVerifiedAt != nil {
		log.Warn().Any("payload", req).Msg("repo::VerifyEmail - Email already verified")
		return errmsg.NewHttpErrors(400, errmsg.WithMessage("Email already verified"))
	}

	if tokenInDB.ExpirationDate.Before(time.Now().UTC()) {
		log.Warn().Any("payload", req).Msg("repo::VerifyEmail - Token expired")
		return errmsg.NewHttpErrors(400, errmsg.WithMessage("Your token is invalid or expired, please request new email verification token"))
	}

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::VerifyEmail - Error while starting transaction")
		return err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::VerifyEmail - Error occurred, rolling back transaction")
			if err = tx.Rollback(); err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::VerifyEmail - Error while rolling back transaction")
			}
		}
	}()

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
		log.Error().Err(err).Any("payload", req).Msg("repo::VerifyEmail - Error while executing query")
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
		log.Error().Err(err).Any("payload", req).Msg("repo::VerifyEmail - Error while executing query")
		return err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::VerifyEmail - Error while committing transaction")
		return err
	}

	return nil
}

func (r *userRepo) ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) (domain.ResendEmailVerificationResult, error) {
	var (
		err      error
		roleName string
		tokenId  = ulid.Make().String()
		userId   = req.UserId
		user     = domain.User{}
		result   = domain.ResendEmailVerificationResult{}
	)

	query := `
		SELECT
			email, email_verified_at
		FROM users
		WHERE
			id = $1
	`
	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ResendEmailVerification - Error while starting transaction")
		return result, err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::ResendEmailVerification - Error occurred, rolling back transaction")
			if err = tx.Rollback(); err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::ResendEmailVerification - Error while rolling back transaction")
			}
		}
	}()

	err = tx.GetContext(ctx, &user, query, userId)
	if err != nil {
		if err == sql.ErrNoRows {
			err = nil
			log.Warn().Any("payload", req).Msg("repo::ResendEmailVerification - User not found")
			return result, errmsg.NewHttpErrors(404, errmsg.WithMessage("User not found"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::ResendEmailVerification - Error while fetching user")
		return result, err
	}

	if user.EmailVerifiedAt != nil {
		log.Warn().Any("payload", req).Msg("repo::ResendEmailVerification - User already verified")
		err = errmsg.NewHttpErrors(403).Message("You already verified")
		return result, err
	}

	confirmationKeyBytes, err := bcrypt.GenerateFromPassword([]byte(user.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ResendEmailVerification - Error while generating confirmation key")
		return result, err
	}

	var (
		confirmationKey      = base64.StdEncoding.EncodeToString([]byte(confirmationKeyBytes))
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
		DELETE FROM email_verification_tokens
		WHERE user_id = $1
	`

	_, err = tx.ExecContext(ctx, query, userId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ResendEmailVerification - Error while deleting token")
		return result, err
	}

	query = `
		INSERT INTO email_verification_tokens (
			id,
			user_id,
			token,
			expiration_date
		)
		VALUES (:id, :user_id, :token, :expiration_date)
	`

	_, err = tx.NamedExecContext(ctx, query, token)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ResendEmailVerification - Error while inserting token")
		return result, err
	}

	queryRoleName := `
		SELECT
			r.name
		FROM
			users u
		JOIN
			roles r ON u.role_id = r.id
		WHERE
			u.id = $1
	`

	err = tx.GetContext(ctx, &roleName, queryRoleName, userId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ResendEmailVerification - Error while fetching role name")
		return result, err
	}

	result = domain.ResendEmailVerificationResult{
		Email: user.Email,
		Token: tokenBody,
	}

	if roleName == "commercial" {
		result.Mode = "commercial"
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ResendEmailVerification - Error while committing transaction")
		return result, err
	}

	return result, nil
}
