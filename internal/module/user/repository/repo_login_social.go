package repository

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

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
					users (id, role_id, first_name, last_name, email, password, email_verified_at, created_at, username)
				VALUES
					(:id, (SELECT id FROM roles WHERE name = 'business'), :first_name, :last_name, :email, 'undefined', NOW(), NOW(), :username)
				RETURNING
					id, role_id, first_name, last_name, email, email_verified_at, created_at
			`

			nstmt, err := tx.PrepareNamedContext(ctx, query)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while preparing query")
				return res, err
			}
			defer nstmt.Close()

			username := strings.Split(req.Email, "@")
			randomSuffix := fmt.Sprintf("%s%s%s%s%s",
				gofakeit.Letter(), gofakeit.Letter(), gofakeit.Letter(), gofakeit.Digit(), gofakeit.Digit(),
			)
			arg := map[string]any{
				"id":         userUlid,
				"first_name": req.Fname,
				"last_name":  req.Lname,
				"email":      req.Email,
				"username":   username[0] + randomSuffix,
			}

			err = nstmt.QueryRowxContext(ctx, arg).StructScan(&user)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-LoginWithSocial Error while executing query")
				return res, err
			}

			// query = `
			// 	INSERT INTO
			// 		user_details (id, user_id, profile_picture_url)
			// 	VALUES
			// 		(:id, :user_id, :profile_picture_url)
			// `

			query = `
				WITH city AS (
					SELECT latitude, longitude
					FROM cities
					WHERE id = '01HY8HXQNCV0JR4J2AKJBVYBV4'
				)
				INSERT INTO
					businesses (id, name, user_id, image_url, city_id, latitude, longitude)
				VALUES(
					:id, :name, :user_id, :image_url, :city_id, (SELECT latitude FROM city), (SELECT longitude FROM city)
				)
			`

			arg = map[string]any{
				"id":      userDetailUlid,
				"name":    req.Fname + " " + req.Lname,
				"user_id": userUlid,
				"city_id": "01HY8HXQNCV0JR4J2AKJBVYBV4",
			}

			if req.PicURL != nil {
				arg["image_url"] = req.PicURL
			} else {
				arg["image_url"] = nil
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
			image_url as profile_picture_url
		FROM
			businesses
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
