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

func (r *crownerRepo) UpdateCommunityTutor(ctx context.Context, req *dto.UpdateCommunityTutorRequest) error {
	var (
		arg = make(map[string]any)
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-UpdateCommunityTutor failed to begin transaction")
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE
			crowners
		SET
			title = :title,
			city_id = :city_id,
			address = :address,
			latitude = :latitude,
			longitude = :longitude,
			about = :about,
			acceptance_status = 1,
			updated_at = NOW()
	`
	arg["title"] = req.Title
	arg["city_id"] = req.CityId
	arg["address"] = req.Address
	arg["latitude"] = req.Lat
	arg["longitude"] = req.Long
	arg["about"] = req.About

	if req.ImgUrl != nil && req.ImgFilename != nil {
		query += `, image_url = :image_url, image_filename = :image_filename`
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

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-UpdateCommunityTutor failed to commit transaction")
		return err
	}

	return nil
}

func (r *crownerRepo) ListCommunityTutorInterests(ctx context.Context, req *dto.ListCommunityTutorInterestsRequest) (domain.InterestResult, error) {
	type (
		dao struct {
			TotalData     int     `db:"total_data"`
			UserId        string  `db:"user_id"`
			Fname         string  `db:"first_name"`
			Lname         string  `db:"last_name"`
			Email         string  `db:"email"`
			ProfilePicUrl *string `db:"profile_picture_url"`
		}
	)

	var (
		res = domain.InterestResult{}
		arg = make(map[string]any)
	)

	res.Page = req.Page
	res.Paginate = req.Paginate
	res.Data = make([]domain.InterestResultList, 0)
	data := make([]dao, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			ui.user_id,
			u.first_name,
			u.last_name,
			u.email,
			ud.profile_picture_url
		FROM
			crowners_users_interests ui
		LEFT JOIN
			users u ON u.id = ui.user_id
		LEFT JOIN
			user_details ud ON ud.user_id = ui.user_id
		LEFT JOIN
			crowners c ON c.id = ui.crowner_id
		WHERE
			ui.crowner_id = :crowner_id
	`
	arg["crowner_id"] = req.Id

	if req.Role != "admin" && req.Role != "superadmin" {
		query += `
			AND 1 = (
				CASE
					WHEN c.user_id = :user_id THEN 1
					WHEN c.user_id != :user_id AND c.is_visible = TRUE AND c.acceptance_status = 2 THEN 1
					ELSE 0
				END
			)
		`
		arg["user_id"] = req.UserId
	}

	if !req.WithSoftDeleted {
		query += ` AND c.deleted_at IS NULL`
	}

	query += ` LIMIT :limit OFFSET :offset`
	arg["limit"] = res.Paginate
	arg["offset"] = (res.Page - 1) * res.Paginate

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListCommunityTutorInterests failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListCommunityTutorInterests failed to select context")
		return res, err
	}

	for _, d := range data {
		res.Data = append(res.Data, domain.InterestResultList{
			UserId:        d.UserId,
			Fname:         d.Fname,
			Lname:         d.Lname,
			Email:         d.Email,
			ProfilePicUrl: d.ProfilePicUrl,
		})
	}

	if len(data) > 0 {
		res.TotalData = data[0].TotalData
	}
	res.CountTotalPage()

	return res, nil
}
