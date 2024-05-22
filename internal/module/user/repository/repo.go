package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/ports"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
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

func (r *userRepo) ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) (domain.User, error) {
	panic("not implemented") // TODO: Implement
}

func (r *userRepo) Me(ctx context.Context, req *dto.MeRequest) (domain.MeResult, error) {
	var (
		result = domain.MeResult{}
		query  string
	)
	if req.Role == "client" {
		query = `
			SELECT
				u.id,
				u.first_name,
				u.last_name,
				u.email,
				u.email_verified_at,
				ud.subscribe_newsletter,
				ud.dob,
				ud.phone_number,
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
			&result.Detail.Subscribe,
			&result.Detail.Dob,
			&result.Detail.Phone,
			&result.City,
			&result.State,
		)
		if err != nil {
			log.Error().Err(err).Msg("repository::userRepo-Me Error while fetching user")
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
			log.Error().Err(err).Msg("repository::userRepo-Me Error while fetching user")
			return result, err
		}
	}

	return result, nil
}
