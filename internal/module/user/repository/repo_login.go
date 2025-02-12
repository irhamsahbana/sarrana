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
		user     = domain.User{}
		detail   = domain.UserDetail{}
		role     = domain.Role{}
		res      = domain.LoginResult{}
		query    string
		roleName string
		userArgs = make([]interface{}, 0)
	)

	switch req.Role {
	case "user":
		roleName = "client"
	case "commercial":
		roleName = "commercial"
	case "admin":
		roleName = "admin"
	case "superadmin":
		roleName = "admin"
	case "business":
		roleName = "business"
	}

	query = `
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
			email = ?
	`
	userArgs = append(userArgs, req.Email)

	if roleName != "admin" {
		query += ` AND role_id = (SELECT id FROM roles WHERE name = ?)`
		userArgs = append(userArgs, roleName)
	}

	err := r.db.GetContext(ctx, &user, r.db.Rebind(query), userArgs...)
	if err != nil {
		if err == sql.ErrNoRows {
			return res, errmsg.NewHttpErrors(400, errmsg.WithMessage("Invalid credentials"))
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-Login Error while executing query")
		return res, err
	}

	// compare password
	isValidPassword := pkg.ComparePassword(user.Pass, req.Pass)
	if !isValidPassword {
		log.Warn().Any("payload", req).Msg("repository::userRepo-Login Invalid credentials")
		return res, errmsg.NewHttpErrors(400, errmsg.WithMessage("Invalid credentials"))
	}

	if req.Role == "business" {
		query = `
		SELECT
			CASE
				WHEN u.username IS NOT NULL THEN u.username
				ELSE b.name
			END AS first_name,
			ci.name AS city,
			st.name AS province,
			b.image_url as profile_picture_url,
			b.coordinates,
			b.id AS business_id
		FROM
			businesses b
		JOIN
			users u ON b.user_id = u.id
		LEFT JOIN
			cities ci ON b.city_id = ci.id
		LEFT JOIN
			states st ON ci.state_id = st.id
		WHERE
			user_id = $1
	`

		err = r.db.GetContext(ctx, &detail, query, user.Id)
		if err != nil {
			if err != sql.ErrNoRows {
				log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-Login Error while executing query")
				return res, err
			}
		}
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
	res.Detail = detail
	res.Role = role

	return res, nil
}
