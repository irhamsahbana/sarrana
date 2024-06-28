package repository

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (r *userRepo) ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) (domain.ForgotPasswordResult, error) {
	var (
		tokenId = ulid.Make().String()
		user    = domain.User{}
		role    = domain.Role{}
		result  = domain.ForgotPasswordResult{}
	)

	query := `
		SELECT
			id,
			role_id,
			email
		FROM users
		WHERE
			email = $1
	`

	err := r.db.GetContext(ctx, &user, query, req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repository::userRepo-ForgotPassword User not found")
			return result, nil
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ForgotPassword Error while fetching user")
		return result, err
	}

	query = `
		SELECT
			name
		FROM roles
		WHERE
			id = $1
	`

	err = r.db.GetContext(ctx, &role, query, user.RoleId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ForgotPassword Error while fetching role")
		return result, err
	}

	confirmationKeyBytes, err := bcrypt.GenerateFromPassword([]byte(user.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ForgotPassword Error while generating confirmation key")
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
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ForgotPassword Error while inserting token")
		return result, err
	}

	result.Email = user.Email
	result.Role = role.Name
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
			log.Warn().Any("payload", req).Msg("repository::userRepo-ValidateResetPasswordToken Invalid token")
			return errmsg.NewHttpErrors(400, errmsg.WithMessage("Your token is invalid or expired, please request new password reset token"))
		}
		log.Error().Err(err).Msg("repository::userRepo-ValidateResetPasswordToken Error while fetching token")
		return err
	}

	if time.Now().UTC().After(token.ExpirationDate) {
		log.Warn().Any("payload", req).Any("payload", req).Msg("repository::userRepo-ValidateResetPasswordToken Token expired")
		return errmsg.NewHttpErrors(400, errmsg.WithMessage("Your token is invalid or expired, please request new password reset token"))
	}

	return nil
}

func (r *userRepo) ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error {
	var (
		err   error
		token = domain.PasswordResetToken{}
	)

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ResetPassword Error while starting transaction")
		return err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ResetPassword Rolling back transaction")
			if err = tx.Rollback(); err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ResetPassword Error while rolling back transaction")
			}
		}
	}()

	query := `
		SELECT user_id, expiration_date
		FROM password_reset_tokens
		WHERE
			token = $1
	`

	err = tx.GetContext(ctx, &token, query, req.Token)
	if err != nil {
		if err == sql.ErrNoRows {
			err = nil
			log.Warn().Any("payload", req).Msg("repository::userRepo-ResetPassword Invalid token")
			return errmsg.NewHttpErrors(400, errmsg.WithMessage("Your token is invalid or expired, please request new password reset token"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ResetPassword Error while fetching token")
		return err
	}

	if time.Now().UTC().After(token.ExpirationDate) {
		log.Warn().Any("payload", req).Msg("repository::userRepo-ResetPassword Token expired")
		return errmsg.NewHttpErrors(400, errmsg.WithMessage("Your token is invalid or expired, please request new password reset token"))
	}

	query = `
		UPDATE users
		SET password = $1
		WHERE
			id = $2
	`

	_, err = tx.ExecContext(ctx, query, req.Pass, token.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ResetPassword Error while updating password")
		return err
	}

	query = `
		DELETE FROM password_reset_tokens
		WHERE token = $1
	`

	_, err = tx.ExecContext(ctx, query, req.Token)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ResetPassword Error while deleting token")
		return err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-ResetPassword Error while committing transaction")
		return err
	}

	return nil
}

func (r *userRepo) UpdatePassword(ctx context.Context, req *dto.UpdatePasswordRequest) error {
	var (
		user = domain.User{}
	)

	query := `
		SELECT password
		FROM users
		WHERE
			id = $1
	`

	err := r.db.GetContext(ctx, &user, query, req.UserId)
	if err != nil {
		if err == sql.ErrNoRows {
			return errmsg.NewHttpErrors(400, errmsg.WithMessage("User not found"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdatePassword Error while fetching user")
		return err
	}

	valid := pkg.ComparePassword(user.Pass, req.CurrentPass)
	if !valid {
		log.Warn().Any("payload", req).Msg("repository::userRepo-UpdatePassword Invalid current password")
		return errmsg.NewHttpErrors(400, errmsg.WithErrors("current_password", "Invalid current password"))
	}

	query = `
		UPDATE users
		SET password = $1
		WHERE
			id = $2
	`

	_, err = r.db.ExecContext(ctx, query, req.NewPass, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdatePassword Error while updating password")
		return err
	}

	return nil
}
