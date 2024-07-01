package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/gosimple/slug"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) UpdateCommunityTutor(ctx context.Context, req *dto.UpdateCommunityTutorRequest) error {
	var (
		err error
		arg = make(map[string]any)
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-UpdateCommunityTutor failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Msg("repository::crownerRepo-UpdateCommunityTutor rolling back transaction")
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Msg("repository::crownerRepo-UpdateCommunityTutor failed to rollback transaction")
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
			acceptance_status = 1,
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

	nsmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateCommunityTutor failed to prepare named context")
		return err
	}
	defer nsmt.Close()

	_, err = nsmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateCommunityTutor failed to execute named context")
		return err
	}

	query = `
		DELETE FROM crowners_tags
		WHERE crowner_id = $1
	`

	_, err = tx.ExecContext(ctx, query, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateCommunityTutor failed to execute")
		return err
	}

	if len(req.Tags) > 0 {
		query = `INSERT INTO crowners_tags (id, crowner_id, tag_id) VALUES (:id, :crowner_id, :tag_id)`
		tagMaps := make([]map[string]any, len(req.Tags))
		for i, tag := range req.Tags {
			tagMaps[i] = map[string]any{
				"id":         ulid.Make().String(),
				"crowner_id": req.Id,
				"tag_id":     tag,
			}
		}

		_, err = tx.NamedExecContext(ctx, query, tagMaps)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateCommunityTutor failed to execute named context")
			return err
		}
	}

	query = `
		UPDATE
			crowners_community_tutor_listings
		SET
			hourly_rate = $1
		WHERE
			crowner_id = $2
	`
	_, err = tx.ExecContext(ctx, query, req.HourlyRate, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateCommunityTutor failed to execute")
		return err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-UpdateCommunityTutor failed to commit transaction")
		return err
	}

	return nil
}
