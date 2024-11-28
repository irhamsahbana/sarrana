package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) GetCommercialProfile(ctx context.Context, userId string) (entity.CommercialProfile, error) {
	var result entity.CommercialProfile

	query := `
		SELECT
			c.city_id,
			c.service_id,
			ci.state_id AS province_id,
			c.name,
			c.address,
			ci.name AS city,
			st.name AS province,
			c.phone_number,
			c.business_license,
			c.image_url,
			c.image_filename,
			c.latitude,
			c.longitude,
			c.about,
			cs.is_accepted AS is_accepted,
			cs.name AS service
		FROM
			commercials c
		JOIN
			cities ci ON c.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		JOIN
			commercial_services cs ON c.service_id = cs.id
		WHERE
			c.user_id = ?
	`

	err := r.db.GetContext(ctx, &result, r.db.Rebind(query), userId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", userId).Msg("repo::GetCommercialProfile - No data found")
			return result, errmsg.NewHttpErrors(404).Message("Data not found")
		}
		log.Error().Err(err).Any("payload", userId).Msg("repo::GetCommercialProfile - Failed to get profile")
		return result, err
	}

	return result, nil
}

func (r *commercialRepo) UpdateCommercialProfile(ctx context.Context, req *entity.UpdateCommProfileReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateCommercialProfile - Failed to start transaction")
		return err
	}

	args := make([]interface{}, 0)
	query := `
		UPDATE commercials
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
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateCommercialProfile - Failed to update profile")
		return err
	}

	return tx.Commit()
}
