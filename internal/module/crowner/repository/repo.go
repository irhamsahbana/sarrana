package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/ports"
	"time"

	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jmoiron/sqlx"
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

func (c *crownerRepo) UpdateCommunity(ctx context.Context, req *dto.UpdateCommunityRequest) error {
	panic("TODO: Implement")
}

func (c *crownerRepo) DeleteCommunity(ctx context.Context, req *dto.DeleteCommunityRequest) error {
	panic("TODO: Implement")
}

func (c *crownerRepo) DetailCommunity(ctx context.Context, req *dto.DetailCommunityRequest) (domain.DetailCommunityResult, error) {
	panic("TODO: Implement")
}

func (c *crownerRepo) ListCommunities(ctx context.Context, req *dto.ListCommunityRequest) (domain.CommunitiesResult, error) {
	type (
		Result struct {
			TotalData  int       `db:"total_data"`
			Id         string    `db:"id"`
			CityId     string    `db:"city_id"`
			ProvinceId string    `db:"province_id"`
			Title      string    `db:"title"`
			City       string    `db:"city"`
			Province   string    `db:"province"`
			Acceptance int64     `db:"acceptance_status"`
			IsVisible  bool      `db:"is_visible"`
			ImgUrl     *string   `db:"image_url"`
			CreatedAt  time.Time `db:"created_at"`
			UpdatedAt  time.Time `db:"updated_at"`
		}
	)

	var (
		res  = domain.CommunitiesResult{}
		data = make([]Result, 0)
		arg  = make(map[string]any)
	)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			c.title,
			c.acceptance_status,
			c.is_visible,
			c.image_url,
			c.created_at,
			c.updated_at,
			ci.state_id AS province_id,
			ci.name AS city,
			st.name AS province
		FROM
			crowners c
		LEFT JOIN
			cities ci ON c.city_id = ci.id
		LEFT JOIN
			states st ON ci.state_id = st.id
		WHERE
			c.listing_type = 2
	`

	if req.Role != "superadmin" && req.Role != "admin" {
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

	if req.Title != "" {
		query += ` AND c.title ILIKE '%' || :title || '%'`
		arg["title"] = req.Title
	}

	if !req.WithSoftDeleted {
		query += " AND c.deleted_at IS NULL"
	}

	if req.SortBy != "" {
		sortByMap := map[string]string{
			"created_at": "c.created_at",
			"title":      "c.title",
		}

		if sortBy, ok := sortByMap[req.SortBy]; ok {
			query += " ORDER BY " + sortBy + " " + req.SortType
		} else {
			query += " ORDER BY c.created_at " + req.SortType
		}
	}

	query += " LIMIT :paginate OFFSET :offset"
	arg["paginate"] = req.Paginate
	arg["offset"] = (req.Page - 1) * req.Paginate

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListCommunities failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListCommunities failed to select named context")
		return res, err
	}

	for _, item := range data {
		res.Data = append(res.Data, domain.CommunityResultList{
			Id:             item.Id,
			CityId:         item.CityId,
			ProvinceId:     item.ProvinceId,
			Title:          item.Title,
			City:           item.City,
			Province:       item.Province,
			AcceptanceStat: item.Acceptance,
			IsVisible:      item.IsVisible,
			ImgUrl:         item.ImgUrl,
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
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

func (c *crownerRepo) ListCommunityFollowers(ctx context.Context, req *dto.ListCommunityFollowersRequest) (domain.CommunityFollowersResult, error) {
	panic("TODO: Implement")
}
