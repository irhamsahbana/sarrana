package repository

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *userRepo) Login(ctx context.Context, req *dto.LoginRequest) (domain.LoginResult, error) {
	var (
		user = domain.User{}
		role = domain.Role{}
		res  = domain.LoginResult{}
	)

	query := `
		SELECT
			id,
			role_id,
			first_name,
			last_name,
			email,
			password,
			email_verified_at,
			created_at
		FROM
			users
		WHERE
			email = $1
	`

	err := r.db.GetContext(ctx, &user, query, req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return res, errmsg.NewHttpErrors(400, "email", "invalid credentials.")
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-Login Error while executing query")
		return res, err
	}

	// compare password
	isValidPassword := pkg.ComparePassword(user.Pass, req.Pass)
	if !isValidPassword {
		log.Warn().Any("payload", req).Msg("repository::userRepo-Login Invalid credentials")
		return res, errmsg.NewHttpErrors(400, "email", "Invalid credentials")
	}

	query = `
		SELECT
			name
		FROM
			roles
		WHERE
			id = $1
	`

	err = r.db.GetContext(ctx, &role, query, user.RoleId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-Login Error while executing query")
		return res, err
	}

	query = `
		UPDATE
			users
		SET
			last_login = NOW()
		WHERE
			id = $1
	`

	_, err = r.db.ExecContext(ctx, query, user.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-Login Error while executing query")
		return res, err
	}

	res.User = user
	res.Role = role

	return res, nil
}
