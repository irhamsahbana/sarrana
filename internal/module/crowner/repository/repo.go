package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/ports"
	"time"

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
	type (
		dao struct {
			TotalData      int       `db:"total_data"`
			Id             string    `db:"id"`
			CityId         string    `db:"city_id"`
			ProvinceId     string    `db:"province_id"`
			City           string    `db:"city"`
			Province       string    `db:"province"`
			Title          string    `db:"title"`
			ImgUrl         *string   `db:"image_url"`
			AcceptanceStat int64     `db:"acceptance_status"`
			IsVisible      bool      `db:"is_visible"`
			CreatedAt      time.Time `db:"created_at"`
			UpdatedAt      time.Time `db:"updated_at"`
		}
	)

	var (
		res  = domain.CommunityTutorsResult{}
		arg  = make(map[string]any)
		data = make([]dao, 0)
	)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			ci.name AS city,
			st.name AS province,
			c.title,
			c.image_url,
			c.acceptance_status,
			c.is_visible,
			c.created_at,
			c.updated_at
		FROM
			crowners c
		LEFT JOIN
			cities ci ON c.city_id = ci.id
		LEFT JOIN
			states st ON ci.state_id = st.id
		WHERE
			c.listing_type = 3
	`

	if !req.WithSoftDeleted {
		query += "AND c.deleted_at IS NULL"
	}

	if req.Role != "superadmin" && req.Role != "admin" {
		query += `
			AND 1 = (
				CASE
					WHEN c.user_id = :user_id THEN 1
					WHEN c.user_id != :user_id AND c.acceptance_status = 2 AND c.is_visible = TRUE THEN 1
					ELSE 0
				END
			)
		`
		arg["user_id"] = req.UserId
	}

	if req.Title != "" {
		query += "AND c.title ILIKE '%' || :title || '%' "
		arg["title"] = req.Title
	}

	if req.AcceptanceStat != "" {
		query += "AND c.acceptance_status = :acceptance_status "
		arg["acceptance_status"] = req.AcceptanceStat
	}

	if req.IsVisible != "" {
		query += "AND c.is_visible = :is_visible "
		arg["is_visible"] = req.IsVisible
	}

	sortByMap := map[string]string{
		"title":      "c.title",
		"created_at": "c.created_at",
	}

	if _, ok := sortByMap[req.SortBy]; !ok {
		req.SortBy = "created_at"
	}

	query += "ORDER BY " + sortByMap[req.SortBy] + " " + req.SortType + " "
	query += "LIMIT :limit OFFSET :offset"
	arg["limit"] = req.Paginate
	arg["offset"] = (req.Page - 1) * req.Paginate

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListCommunityTutors failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListCommunityTutors failed to select named context")
		return res, err
	}

	for _, d := range data {
		res.Data = append(res.Data, domain.CommunityTutorResultList{
			Id:             d.Id,
			CityId:         d.CityId,
			ProvinceId:     d.ProvinceId,
			City:           d.City,
			Province:       d.Province,
			Title:          d.Title,
			ImgUrl:         d.ImgUrl,
			AcceptanceStat: d.AcceptanceStat,
			IsVisible:      d.IsVisible,
			CreatedAt:      d.CreatedAt,
			UpdatedAt:      d.UpdatedAt,
		})
	}

	if len(data) > 0 {
		res.TotalData = data[0].TotalData
	}

	res.Page = req.Page
	res.Paginate = req.Paginate
	res.CountTotalPage()

	return res, nil
}

func (r *crownerRepo) ListCommunityTutorInterests(ctx context.Context, req *dto.ListCommunityTutorInterestsRequest) (domain.InterestResult, error) {
	panic("TODO: Implement")
}
