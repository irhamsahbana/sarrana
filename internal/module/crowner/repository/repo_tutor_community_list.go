package repository

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"
	"time"

	"github.com/rs/zerolog/log"
)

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
			HourlyRate     float64   `db:"hourly_rate"`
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
			ct.hourly_rate,
			c.created_at,
			c.updated_at
		FROM
			crowners c
		LEFT JOIN
			crowners_community_tutor_listings ct ON c.id = ct.crowner_id
		LEFT JOIN
			cities ci ON c.city_id = ci.id
		LEFT JOIN
			states st ON ci.state_id = st.id
		WHERE
			c.listing_type = 3
	`

	if !req.WithSoftDeleted {
		query += " AND c.deleted_at IS NULL"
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
		if req.OnlyOwnerOccupied { // for client that act as owner
			query += " AND c.user_id = :user_id "
		}

		arg["user_id"] = req.UserId

	}

	if req.Title != "" {
		query += " AND c.title ILIKE '%' || :title || '%' "
		arg["title"] = req.Title
	}

	if req.AcceptanceStat != "" {
		query += " AND c.acceptance_status = :acceptance_status "
		arg["acceptance_status"] = req.AcceptanceStatInt
	}

	if req.IsVisible != "" {
		query += " AND c.is_visible = :is_visible "
		arg["is_visible"] = req.IsVisible
	}

	sortByMap := map[string]string{
		"title":      "c.title",
		"created_at": "c.created_at",
	}

	if _, ok := sortByMap[req.SortBy]; !ok {
		req.SortBy = "created_at"
	}

	query += " ORDER BY " + sortByMap[req.SortBy] + " " + req.SortType + " "
	query += " LIMIT :limit OFFSET :offset"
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
			HourlyRate:     d.HourlyRate,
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
