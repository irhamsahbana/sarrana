package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) UpdateProfile(ctx context.Context, req *entity.UpdateProfileReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Failed to start transaction")
		return err
	}
	defer func() {
		if err != nil {
			errRB := tx.Rollback()
			if errRB != nil {
				log.Error().Err(errRB).Any("payload", req).Msg("repo::UpdateProfile - Failed to rollback transaction")
			}
			return
		}
		errCommit := tx.Commit()
		if errCommit != nil {
			log.Error().Err(errCommit).Any("payload", req).Msg("repo::UpdateProfile - Failed to commit transaction")
		}
	}()

	// check if service other is provided
	// if yes, insert new service
	if req.ServiceOther != nil {
		query := `INSERT INTO business_services (id, name) VALUES (?, ?)`
		serviceId := ulid.Make().String()
		req.ServiceId = &serviceId
		_, err = tx.ExecContext(ctx, tx.Rebind(query), req.ServiceId, req.ServiceOther)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Failed to insert new service")
			return errmsg.NewHttpErrors(500).Message("Failed to create new service")
		}
	}

	// get business profile
	type profile struct {
		IsPersonal      bool    `db:"is_personal"`
		Phone           *string `db:"phone_number"`
		PhoneVerifiedAt *string `db:"phone_number_verified_at"`
	}

	var p profile

	queryProfile := `
		SELECT
			CASE
				WHEN license_url IS NULL THEN TRUE
				ELSE FALSE
			END AS is_personal,
			phone_number,
			phone_number_verified_at
		FROM businesses
		WHERE user_id = ? AND deleted_at IS NULL
	`

	err = tx.GetContext(ctx, &p, tx.Rebind(queryProfile), req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Failed to get profile")
		return errmsg.NewHttpErrors(500).Message("Failed to get profile")
	}

	// update username for personal account
	if p.IsPersonal {
		if req.Username == nil {
			log.Warn().Any("payload", req).Msg("repo::UpdateProfile - Username is required for personal account")
			err = errmsg.NewHttpErrors(400).Add("username", "username is required for personal account")
			return err
		}

		query := `
			UPDATE users
			SET
				username = ?
			WHERE id = ?
			AND deleted_at IS NULL
		`

		_, err = tx.ExecContext(ctx, tx.Rebind(query), req.Username, req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Failed to update username")
			return errmsg.NewHttpErrors(500).Message("Failed to update username")
		}
	}

	// reset phone number verification if phone number changed
	if p.Phone != nil && *p.Phone != req.Phone {
		p.PhoneVerifiedAt = nil
	}

	// update business profile
	args := make([]any, 0, 8)
	query := `
		UPDATE businesses
		SET
			city_id = ?,
			service_id = ?,
			name = ?,
			phone_number = ?,
			phone_number_verified_at = ?,
			latitude = ?,
			longitude = ?,
			about = ?,
			address = ?
	`
	args = append(args,
		req.CityId, req.ServiceId, req.Name,
		req.Phone, p.PhoneVerifiedAt,
		req.Lat, req.Lng,
		req.About, req.Address,
	)

	query += " WHERE user_id = ? AND deleted_at IS NULL"
	args = append(args, req.UserId)

	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Failed to update profile")
		return err
	}

	return nil
}
