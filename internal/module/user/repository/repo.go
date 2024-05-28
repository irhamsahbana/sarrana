package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/ports"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/oklog/ulid/v2"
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

func (r *userRepo) UpdateInterest(ctx context.Context, req *dto.UpdateInterestRequest) error {
	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateInterest Error while starting transaction")
		return err
	}
	defer tx.Rollback()

	query := `
		DELETE FROM users_tags
		WHERE user_id = $1
	`

	_, err = tx.ExecContext(ctx, query, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateInterest Error while deleting user tags")
		return err
	}

	query = `
		INSERT INTO users_tags (
			id,
			user_id,
			tag_id
		)
		VALUES (:id, :user_id, :tag_id)
	`

	// Create a map to hold the parameter values
	params := make([]map[string]any, len(req.Interests))
	for i, tagId := range req.Interests {
		params[i] = map[string]any{
			"id":      ulid.Make().String(),
			"user_id": req.UserId,
			"tag_id":  tagId,
		}
	}

	// Bulk insert
	_, err = tx.NamedExecContext(ctx, query, params)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateInterest Error while inserting user tags")
		return err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateInterest Error while committing transaction")
		return err
	}

	return nil
}

func (r *userRepo) UpdateProfile(ctx context.Context, req *dto.UpdateProfileRequest) error {
	var (
		user = domain.User{
			Id:    req.UserId,
			Fname: req.Fname,
			Lname: req.Lname,
		}

		userDetail = domain.UserDetail{
			UserId:    req.UserId,
			CityId:    req.CityId,
			Subscribe: req.Subscribe,
			Dob:       &req.Dob,
			About:     req.About,
		}
	)

	query := `
		UPDATE
			users
		SET
			first_name = :first_name,
			last_name = :last_name
		WHERE
			id = :id
	`

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateProfile Error while starting transaction")
		return err
	}
	defer tx.Rollback()

	nstmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateProfile Error while preparing query")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, user)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateProfile Error while executing query")
		return err
	}

	query = `
		UPDATE
			user_details
		SET
			city_id = :city_id,
			subscribe_newsletter = :subscribe_newsletter,
			dob = :dob,
			about = :about
		WHERE
			user_id = :user_id
	`

	nstmt2, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateProfile Error while preparing query")
		return err
	}
	defer nstmt2.Close()

	_, err = nstmt2.ExecContext(ctx, userDetail)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateProfile Error while executing query")
		return err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateProfile Error while committing transaction")
		return err
	}

	return nil
}

func (r *userRepo) UpdateEmail(ctx context.Context, req *dto.UpdateEmailRequest) error {
	var (
		user = domain.User{
			Id:    req.UserId,
			Email: req.Email,
		}
	)

	query := `
		UPDATE
			users
		SET
			email = :email,
			email_verified_at = NULL
		WHERE
			id = :id
	`

	_, err := r.db.NamedExecContext(ctx, query, user)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdateEmail Error while updating email")
		return err
	}

	return nil
}

func (u *userRepo) UpdatePhoneNumber(ctx context.Context, req *dto.UpdatePhoneRequest) error {
	var (
		detail = domain.UserDetail{
			UserId: req.UserId,
			Phone:  &req.Phone,
		}
	)

	query := `
		UPDATE
			user_details
		SET
			phone_number = :phone_number,
			phone_number_verified_at = NULL
		WHERE
			user_id = :user_id
	`

	_, err := u.db.NamedExecContext(ctx, query, detail)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UpdatePhoneNumber Error while updating phone number")
		return err
	}

	return nil
}
