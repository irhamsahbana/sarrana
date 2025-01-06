package repository

import (
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *businessRepo) UpdateProfile(ctx context.Context, req *entity.UpdateProfileReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Failed to start transaction")
		return err
	}

	args := make([]interface{}, 0)
	query := `
		UPDATE businesses
		SET
			city_id = ?,
			service_id = ?,
			name = ?,
			phone_number = ?,
			business_license = ?,
			latitude = ?,
			longitude = ?,
			about = ?,
			address = ?
	`
	args = append(args,
		req.CityId, req.ServiceId, req.Name,
		req.Phone, req.License,
		req.Lat, req.Lng,
		req.About, req.Address,
	)

	if req.ImgName != "" {
		query += ", image_url = ?, image_filename = ?"
		args = append(args, req.ImgUrl, req.ImgName)
	}

	query += " WHERE user_id = ?"
	args = append(args, req.UserId)

	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		tx.Rollback()
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Failed to update profile")
		return err
	}

	return tx.Commit()
}
