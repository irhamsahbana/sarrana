package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/gosimple/slug"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) CreateCommunityTutor(ctx context.Context, req *dto.CreateCommunityTutorRequest) error {
	var (
		err                error
		resourceUlid       = ulid.Make().String()
		resourceUlidDetail = ulid.Make().String()
		arg                = make(map[string]any)
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-CreateCommunityTutor failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Msg("repository::crownerRepo-CreateCommunityTutor rolling back transaction")
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Msg("repository::crownerRepo-CreateCommunityTutor failed to rollback transaction")
			}
		}
	}()

	query := `
		INSERT INTO
			crowners (
				id,
				city_id,
				user_id,
				listing_type,
				title,
				slug,
				address,
				latitude,
				longitude,
				about,
				image_url,
				image_filename,
				is_visible
			) VALUES (
				:id,
				:city_id,
				:user_id,
				3,
				:title,
				:slug,
				:address,
				:latitude,
				:longitude,
				:about,
				:image_url,
				:image_filename,
				TRUE
			)
	`
	arg["id"] = resourceUlid
	arg["city_id"] = req.CityId
	arg["user_id"] = req.UserId
	arg["title"] = req.Title
	arg["slug"] = slug.Make(req.Title)
	arg["address"] = req.Address
	arg["latitude"] = req.Lat
	arg["longitude"] = req.Long
	arg["about"] = req.About
	arg["image_url"] = req.ImgUrl
	arg["image_filename"] = req.ImgFilename

	nstmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreateCommunityTutor failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreateCommunityTutor failed to execute named context")
		return err
	}

	query = `
		INSERT INTO
			crowners_community_tutor_listings (id, crowner_id, hourly_rate)
		VALUES($1, $2, $3)
	`

	_, err = tx.ExecContext(ctx, query, resourceUlidDetail, resourceUlid, req.HourlyRate)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreateCommunityTutor failed to execute")
		return err
	}

	if len(req.Tags) > 0 {
		query = `
			INSERT INTO
				crowners_tags (id, crowner_id, tag_id)
			VALUES (:id, :crowner_id, :tag_id)
		`

		tagMaps := make([]map[string]any, 0)
		for _, tag := range req.Tags {
			tagMaps = append(tagMaps, map[string]any{
				"id":         ulid.Make().String(),
				"crowner_id": resourceUlid,
				"tag_id":     tag,
			})
		}

		_, err = tx.NamedExecContext(ctx, query, tagMaps)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreateCommunityTutor failed to execute named context")
			return err
		}
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreateCommunityTutor failed to commit")
		return err
	}

	return nil
}
