package repository

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *userRepo) Login(ctx context.Context, req *dto.LoginRequest) (domain.LoginResult, error) {
	var (
		user   = domain.User{}
		detail = domain.UserDetail{}
		role   = domain.Role{}
		res    = domain.LoginResult{}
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

	query = `
		SELECT
			ci.name AS city,
			st.name AS province,
			ud.profile_picture_url,
			ud.coordinates
		FROM
			user_details ud
		LEFT JOIN
			cities ci ON ud.city_id = ci.id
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

func (r *userRepo) LoginWithSocial(ctx context.Context, req *dto.LoginSocialRequest) (domain.LoginResult, error) {
	var (
		err    error
		user   = domain.User{}
		detail = domain.UserDetail{}
		role   = domain.Role{}
		res    = domain.LoginResult{}
	)

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while starting transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error occurred, rolling back transaction")
			if err = tx.Rollback(); err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while rolling back transaction")
			}
		}
	}()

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

	err = tx.GetContext(ctx, &user, query, req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			err = nil
			userUlid := ulid.Make().String()
			userDetailUlid := ulid.Make().String()

			query = `
				INSERT INTO
					users (id, role_id, first_name, last_name, email, password, email_verified_at, created_at)
				VALUES
					(:id, (SELECT id FROM roles WHERE name = 'client'), :first_name, :last_name, :email, 'undefined', NOW(), NOW())
				RETURNING
					id, role_id, first_name, last_name, email, email_verified_at, created_at
			`

			nstmt, err := tx.PrepareNamedContext(ctx, query)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while preparing query")
				return res, err
			}
			defer nstmt.Close()

			arg := map[string]any{
				"id":         userUlid,
				"first_name": req.Fname,
				"last_name":  req.Lname,
				"email":      req.Email,
			}

			err = nstmt.QueryRowxContext(ctx, arg).StructScan(&user)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while executing query")
				return res, err
			}

			query = `
				INSERT INTO
					user_details (id, user_id, profile_picture_url)
				VALUES
					(:id, :user_id, :profile_picture_url)
			`

			arg = map[string]any{
				"id":      userDetailUlid,
				"user_id": userUlid,
			}

			if req.PicURL != nil {
				arg["profile_picture_url"] = req.PicURL
			} else {
				arg["profile_picture_url"] = nil
			}

			nstmt2, err := tx.PrepareNamedContext(ctx, query)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while preparing query")
				return res, err
			}
			defer nstmt2.Close()

			_, err = nstmt2.ExecContext(ctx, arg)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while executing query")
				return res, err
			}
		} else {
			log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while executing query")
			return res, err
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

	err = tx.GetContext(ctx, &role, query, user.RoleId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while executing query")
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

	_, err = tx.ExecContext(ctx, query, user.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while executing query")
		return res, err
	}

	query = `
		SELECT
			profile_picture_url
		FROM
			user_details
		WHERE
			user_id = $1
	`

	err = tx.GetContext(ctx, &detail, query, user.Id)
	if err != nil {
		if err != sql.ErrNoRows {
			log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while executing query")
			return res, err
		}
	}

	res.User = user
	res.Role = role
	res.Detail = detail

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while committing transaction")
		return res, err
	}

	return res, nil
}
