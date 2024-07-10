package repository

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *userRepo) Me(ctx context.Context, req *dto.MeRequest) (domain.MeResult, error) {
	var (
		result = domain.MeResult{}
		query  string
	)
	result.Tags = make([]domain.Tags, 0)

	if req.Role == "client" {
		query = `
			SELECT
				u.id,
				u.first_name,
				u.last_name,
				u.email,
				u.email_verified_at,
				u.created_at,
				ud.subscribe_newsletter,
				ud.dob,
				ud.phone_number,
				ud.phone_number_verified_at,
				ud.profile_picture_url,
				ud.profile_picture_filename,
				ud.about,
				ud.coordinates,
				c.id as city_id,
				c.state_id,
				c.name as city_name,
				s.name as state_name
			FROM users u
			LEFT JOIN user_details ud ON u.id = ud.user_id
			LEFT JOIN cities c ON ud.city_id = c.id
			LEFT JOIN states s ON c.state_id = s.id
			WHERE
				u.id = $1
		`
		err := r.db.QueryRowx(query, req.UserId).Scan(
			&result.User.Id,
			&result.User.Fname,
			&result.User.Lname,
			&result.User.Email,
			&result.User.EmailVerifiedAt,
			&result.User.CreatedAt,
			&result.Detail.Subscribe,
			&result.Detail.Dob,
			&result.Detail.Phone,
			&result.Detail.PhoneVerifiedAt,
			&result.Detail.ProfilePicURL,
			&result.Detail.ProfilePicName,
			&result.Detail.About,
			&result.Detail.Coordinates,
			&result.CityId,
			&result.StateId,
			&result.City,
			&result.State,
		)
		if err != nil {
			if err == sql.ErrNoRows {
				return result, errmsg.NewHttpErrors(404, errmsg.WithMessage("User not found"))
			}

			log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-Me Error while fetching user")
			return result, err
		}
	} else {
		query = `
			SELECT
				id,
				first_name,
				last_name,
				email,
				email_verified_at,
				created_at
			FROM users
			WHERE
				id = $1
		`

		err := r.db.GetContext(ctx, &result.User, query, req.UserId)
		if err != nil {
			if err == sql.ErrNoRows {
				return result, errmsg.NewHttpErrors(404, errmsg.WithMessage("User not found"))
			}
			log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-Me Error while fetching user")
			return result, err
		}
	}

	query = `
		SELECT
			t.id,
			t.title
		FROM
			users_tags ut
		LEFT JOIN
			tags t ON ut.tag_id = t.id
		WHERE
			ut.user_id = $1
	`

	err := r.db.SelectContext(ctx, &result.Tags, query, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-Me Error while fetching user tags")
		return result, err
	}

	return result, nil
}
