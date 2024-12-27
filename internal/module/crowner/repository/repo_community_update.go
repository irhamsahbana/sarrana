package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/gosimple/slug"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (c *crownerRepo) UpdateCommunity(ctx context.Context, req *dto.UpdateCommunityRequest) error {
	var (
		err error
		arg = make(map[string]any)
	)

	tx, err := c.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-UpdateCommunity failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Msg("repository::crownerRepo-UpdateCommunity rolling back transaction")
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Msg("repository::crownerRepo-UpdateCommunity failed to rollback transaction")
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
	arg["id"] = req.Id

	if req.Role != "superadmin" && req.Role != "admin" {
		query += "AND user_id = :user_id"
		arg["user_id"] = req.UserId
	}

	nstmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateCommunity failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateCommunity failed to execute named context")
		return err
	}

	query = `
		DELETE FROM crowners_tags
		USING crowners
		WHERE
			crowners_tags.crowner_id = crowners.id
			AND crowners_tags.crowner_id = :crowner_id
	`
	arg = map[string]any{"crowner_id": req.Id}

	if req.Role != "superadmin" && req.Role != "admin" {
		query += "AND crowners.user_id = :user_id"
		arg["user_id"] = req.UserId
	}

	nstmt2, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateCommunity failed to prepare named context")
		return err
	}
	defer nstmt2.Close()

	_, err = nstmt2.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateCommunity failed to execute named context")
		return err
	}

	if len(req.Tags) > 0 {
		query = `INSERT INTO crowners_tags (id, crowner_id, tag_id) VALUES (:id, :crowner_id, :tag_id)`

		tagMaps := make([]map[string]any, 0)
		for _, tag := range req.Tags {
			tagMaps = append(tagMaps, map[string]any{
				"id":         ulid.Make().String(),
				"crowner_id": req.Id,
				"tag_id":     tag,
			})
		}

		_, err = tx.NamedExecContext(ctx, query, tagMaps)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateCommunity failed to execute named context")
			return err
		}
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-UpdateCommunity failed to commit transaction")
		return err
	}

	return nil
}
