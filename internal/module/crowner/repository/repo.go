package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/ports"

	"codebase-app/internal/module/crowner/dto"
	"context"

	"codebase-app/internal/module/crowner/domain"

	"time"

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

func (c *crownerRepo) ListPublicEvents(ctx context.Context, req *dto.ListPublicEventRequest) (domain.EventsResult, error) {
	type (
		dao struct {
			TotalData     int       `db:"total_data"`
			Id            string    `db:"id"`
			CityId        string    `db:"city_id"`
			ProvinceId    string    `db:"province_id"`
			CommunityId   *string   `db:"community_id"`
			TimezoneId    string    `db:"timezone_id"`
			Title         string    `db:"title"`
			City          string    `db:"city"`
			Province      string    `db:"province"`
			TzId          string    `db:"tz_identifier"`
			GmtOffset     string    `db:"gmt_offset"`
			CommunityName *string   `db:"community_name"`
			DateTime      time.Time `db:"date_time"`
			Price         float64   `db:"price"`
			ImageUrl      *string   `db:"image_url"`
			CreatedAt     time.Time `db:"created_at"`
			UpdatedAt     time.Time `db:"updated_at"`
		}
	)

	var (
		res  = domain.EventsResult{}
		arg  = make(map[string]any)
		data = make([]dao, 0)
	)

	res.Page = req.Page
	res.Paginate = req.Paginate

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			ce.community_id,
			c.title,
			ci.name AS city,
			st.name AS province,
			ce.timezone_id,
			tz.tz_identifier,
			tz.gmt_offset,
			co.title AS community_name,
			ce.date_time,
			ce.price,
			c.image_url,
			c.created_at,
			c.updated_at
		FROM
			crowners c
		LEFT JOIN
			crowners_event_listings ce ON ce.crowner_id = c.id
		LEFT JOIN
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			timezones tz ON tz.id = ce.timezone_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		LEFT JOIN
			crowners co ON co.id = ce.community_id
		WHERE
			c.listing_type = 1
			AND c.acceptance_status = 2
			AND c.is_visible = true
			AND c.deleted_at IS NULL
			AND ce.date_time >= NOW()
	`

	if req.CityId != "" {
		query += ` AND c.city_id = :city_id`
		arg["city_id"] = req.CityId
	}

	if req.CommunityId != "" {
		query += ` AND ce.community_id = :community_id`
		arg["community_id"] = req.CommunityId
	}

	if req.Title != "" {
		query += ` AND c.title ILIKE :title`
		arg["title"] = "%" + req.Title + "%"
	}

	if req.PriceMin != "" {
		query += ` AND ce.price >= :price_min`
		arg["price_min"] = req.PriceMinNum
	}

	if req.PriceMax != "" {
		query += ` AND ce.price <= :price_max`
		arg["price_max"] = req.PriceMaxNum
	}

	if req.EventType == "personal" {
		query += ` AND ce.community_id IS NULL`
	} else if req.EventType == "community" {
		query += ` AND ce.community_id IS NOT NULL`
	}

	if req.StartDate != "" && req.EndDate != "" {
		query += ` AND ce.date_time BETWEEN :start_date AND :end_date`
		arg["start_date"] = req.StartDate
		arg["end_date"] = req.EndDate
	}

	if req.TimezoneId != "" {
		query += ` AND ce.timezone_id = :timezone_id`
		arg["timezone_id"] = req.TimezoneId
	}

	if req.CommunityId != "" {
		query += ` AND ce.community_id = :community_id`
		arg["community_id"] = req.CommunityId
	}

	sortByMap := map[string]string{
		"newest": "ce.date_time ASC",
		"oldest": "ce.date_time DESC",
		"title":  "c.title " + req.SortType,
	}

	if sortBy, ok := sortByMap[req.SortBy]; !ok {
		query += ` ORDER BY c.created_at DESC`
	} else {
		query += ` ORDER BY ` + sortBy
	}

	query += ` LIMIT :paginate OFFSET :offset`
	arg["paginate"] = res.Paginate
	arg["offset"] = (res.Page - 1) * res.Paginate

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListPublicEvents failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListPublicEvents failed to select named context")
		return res, err
	}

	for _, d := range data {
		res.Data = append(res.Data, domain.EventResultList{
			Id:            d.Id,
			CityId:        d.CityId,
			ProvinceId:    d.ProvinceId,
			CommunityId:   d.CommunityId,
			TimezoneId:    d.TimezoneId,
			Title:         d.Title,
			City:          d.City,
			Province:      d.Province,
			TzId:          d.TzId,
			GmtOffset:     d.GmtOffset,
			CommunityName: d.CommunityName,
			Datetime:      d.DateTime,
			Price:         d.Price,
			ImgUrl:        d.ImageUrl,
			CreatedAt:     d.CreatedAt,
			UpdatedAt:     d.UpdatedAt,
		})

		res.TotalData = d.TotalData
	}

	res.CountTotalPage()

	return res, nil
}
