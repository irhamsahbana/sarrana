package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) UpdateEventVisibility(ctx context.Context, req *dto.UpdatePubEventVisibilityRequest) error {
	var (
		arg = make(map[string]any)
	)

	query := `
		UPDATE
			crowners
		SET
			is_visible = :is_visible,
			updated_at = NOW()
		WHERE
			id = :id
			AND deleted_at IS NULL
	`
	arg["id"] = req.EventId
	arg["is_visible"] = req.Visibility

	if req.Role != "superadmin" && req.Role != "admin" {
		query += "AND user_id = :user_id"
		arg["user_id"] = req.UserId
	}

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEventVisibility failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEventVisibility failed to execute named context")
		return err
	}

	return nil
}

func (r *crownerRepo) UpdatePubEvent(ctx context.Context, req *dto.UpdatePubEventRequest) error {
	var (
		arg = make(map[string]any)
	)
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-UpdatePubEvent failed to begin transaction")
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE
			crowners
		SET
			title = :title,
			address = :address,
			latitude = :latitude,
			longitude = :longitude,
			about = :about,
			updated_at = NOW()
	`
	arg["title"] = req.Title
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
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdatePubEvent failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdatePubEvent failed to execute named context")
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
			crowners_event_listings.crowner_id = crowners.id AND
			crowners_event_listings.crowner_id = :crowner_id AND
			crowners.user_id = :user_id AND
			crowners.deleted_at IS NULL
	`

	arg = map[string]any{
		"user_id":     req.UserId,
		"crowner_id":  req.EventId,
		"timezone_id": req.TimezoneId,
		"date_time":   req.Datetime,
		"price":       req.Price,
	}

	nstmt2, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdatePubEvent failed to prepare named context")
		return err
	}
	defer nstmt2.Close()

	_, err = nstmt2.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdatePubEvent failed to execute named context")
		return err
	}

	query = `
	DELETE FROM crowners_tags
	USING crowners
	WHERE
		crowners_tags.crowner_id = crowners.id
		AND crowners_tags.crowner_id = :crowner_id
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
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdatePubEvent failed to prepare named context")
		return err
	}
	defer nstmt3.Close()

	_, err = nstmt3.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdatePubEvent failed to execute named context")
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
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdatePubEvent failed to bulk insert tags")
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdatePubEvent failed to commit transaction")
		return err
	}

	return nil
}
