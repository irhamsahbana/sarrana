package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/ports"

	"codebase-app/internal/module/crowner/dto"
	"context"

	"codebase-app/internal/module/crowner/domain"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

type crownerRepo struct {
	db      *sqlx.DB
	storage *s3.Client
}

func NewCrownerRepo() ports.CrownerRepository {
	return &crownerRepo{
		db:      adapter.Adapters.CrownersPostgres,
		storage: adapter.Adapters.CrownersStorage,
	}
}

func (r *crownerRepo) UpdateVisibility(ctx context.Context, req *dto.UpdateVisibilityRequest) error {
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
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateVisibility failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateVisibility failed to execute named context")
		return err
	}

	return nil
}

func (r *crownerRepo) CreateCommunityTutor(ctx context.Context, req *dto.CreateCommunityTutorRequest) error {
	var (
		resourceUlid       = ulid.Make().String()
		resourceUlidDetail = ulid.Make().String()
		arg                = make(map[string]any)
	)
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-CreateCommunityTutor failed to begin transaction")
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO
			crowners (
				id,
				city_id,
				user_id,
				listing_type,
				title,
				address,
				latitude,
				longitude,
				about,
				image_url,
				image_filename
			) VALUES (
				:id,
				:city_id,
				:user_id,
				3,
				:title,
				:address,
				:latitude,
				:longitude,
				:about,
				:image_url,
				:image_filename
			)
	`
	arg["id"] = resourceUlid
	arg["city_id"] = req.CityId
	arg["user_id"] = req.UserId
	arg["title"] = req.Title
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

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreateCommunityTutor failed to commit")
		return err
	}

	return nil
}

func (r *crownerRepo) UpdateCommunityTutor(ctx context.Context, req *dto.UpdateCommunityTutorRequest) error {

	panic("TODO: Implement")
}

func (r *crownerRepo) DeleteCommunityTutor(ctx context.Context, req *dto.DeleteCommunityTutorRequest) error {
	panic("TODO: Implement")
}

func (r *crownerRepo) DetailCommunityTutor(ctx context.Context, req *dto.DetailCommunityTutorRequest) (domain.DetailCommunityTutorResult, error) {
	panic("TODO: Implement")
}

func (r *crownerRepo) ListCommunityTutors(ctx context.Context, req *dto.ListCommunityTutorRequest) (domain.CommunityTutorsResult, error) {
	panic("TODO: Implement")
}

func (r *crownerRepo) ListCommunityTutorInterests(ctx context.Context, req *dto.ListCommunityTutorInterestsRequest) (domain.InterestResult, error) {
	panic("TODO: Implement")
}
