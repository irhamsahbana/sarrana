package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/gosimple/slug"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) UpdateEvent(ctx context.Context, req *dto.UpdateEventRequest) error {
	var (
		err error
		arg = make(map[string]any)
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-UpdateEvent failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Msg("repository::crownerRepo-UpdateEvent rolling back transaction")
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Msg("repository::crownerRepo-UpdateEvent failed to rollback transaction")
			}
		}
	}()

	query := `
		UPDATE
			crowners
		SET
			title = :title,
			slug = :slug,
			city_id = :city_id,
			address = :address,
			latitude = :latitude,
			longitude = :longitude,
			about = :about,
	`

	if req.Role != "superadmin" && req.Role != "admin" {
		query += `
			is_visible = FALSE,
			acceptance_status = 1,
		`
	}

	query += `
		updated_at = NOW()
	`

	arg["title"] = req.Title
	arg["slug"] = slug.Make(req.Title)
	arg["city_id"] = req.CityId
	arg["address"] = req.Address
	arg["latitude"] = req.Lat
	arg["longitude"] = req.Long
	arg["about"] = req.About

	if req.ImgUrl != nil && req.ImgFilename != nil {
		query += `, image_url = :image_url, image_filename = :image_filename`

		arg["image_url"] = req.ImgUrl
		arg["image_filename"] = req.ImgFilename
	}

	query += `
		WHERE
			id = :id
			AND deleted_at IS NULL
	`
	arg["id"] = req.EventId

	if req.Role != "superadmin" && req.Role != "admin" {
		query += "AND user_id = :user_id"
		arg["user_id"] = req.UserId
	}

	nstmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEvent failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEvent failed to execute named context")
		return err
	}

	query = `
		UPDATE
			crowners_event_listings
		SET
			timezone_id = :timezone_id,
			date_time = :date_time,
			price = :price
		FROM
			crowners
		WHERE
			crowners_event_listings.crowner_id = :crowner_id AND
			crowners.deleted_at IS NULL
	`

	arg = map[string]any{
		"crowner_id":  req.EventId,
		"timezone_id": req.TimezoneId,
		"date_time":   req.Datetime,
		"price":       req.Price,
	}

	nstmt2, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEvent failed to prepare named context")
		return err
	}
	defer nstmt2.Close()

	_, err = nstmt2.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEvent failed to execute named context")
		return err
	}

	query = `
	DELETE FROM crowners_tags
	USING crowners
	WHERE
		crowners_tags.crowner_id = crowners.id
		AND crowners_tags.crowner_id = :crowner_id
		AND crowners.deleted_at IS NULL
	`
	arg = map[string]any{
		"crowner_id": req.EventId,
	}

	if req.Role != "superadmin" && req.Role != "admin" {
		query += "AND crowners.user_id = :user_id"
		arg["user_id"] = req.UserId
	}

	nstmt3, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEvent failed to prepare named context")
		return err
	}
	defer nstmt3.Close()

	_, err = nstmt3.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEvent failed to execute named context")
		return err
	}

	if len(req.Tags) > 0 {
		query = `
			INSERT INTO crowners_tags (id, crowner_id, tag_id) VALUES (:id, :crowner_id, :tag_id)
		`

		tagMaps := make([]map[string]any, 0)
		for _, tagId := range req.Tags {
			tagMaps = append(tagMaps, map[string]any{
				"id":         ulid.Make().String(),
				"crowner_id": req.EventId,
				"tag_id":     tagId,
			})
		}

		_, err = tx.NamedExecContext(ctx, query, tagMaps)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEvent failed to bulk insert tags")
			return err
		}
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEvent failed to commit transaction")
		return err
	}

	return nil
}
