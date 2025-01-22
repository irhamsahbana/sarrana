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

	type profile struct {
		Phone           *string `db:"phone_number"`
		phoneVerifiedAt *string `db:"phone_number_verified_at"`
	}

	var p profile

	queryProfile := `
		SELECT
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

	if p.Phone != nil && *p.Phone != req.Phone { // phone number changed
		p.phoneVerifiedAt = nil
	}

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
		req.Phone, p.phoneVerifiedAt,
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
