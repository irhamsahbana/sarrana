package repository

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"
	"time"

	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) ListEvents(ctx context.Context, req *dto.ListEventRequest) (domain.EventsResult, error) {
	type (
		Result struct {
			TotalData      int       `db:"total_data"`
			Id             string    `db:"id"`
			CityId         string    `db:"city_id"`
			ProvinceId     string    `db:"province_id"`
			TimezoneId     string    `db:"timezone_id"`
			CommunityId    *string   `db:"community_id"`
			City           string    `db:"city"`
			Province       string    `db:"province"`
			TzId           string    `db:"tz_identifier"`
			GmtOffset      string    `db:"gmt_offset"`
			CommunityName  *string   `db:"community_name"`
			Title          string    `db:"title"`
			AcceptanceStat int       `db:"acceptance_status"`
			IsVisible      bool      `db:"is_visible"`
			Datetime       time.Time `db:"date_time"`
			Price          float64   `db:"price"`
			ImgUrl         *string   `db:"image_url"`
			CreatedAt      time.Time `db:"created_at"`
			UpdatedAt      time.Time `db:"updated_at"`
		}
	)

	var (
		res    = domain.EventsResult{}
		offset = (req.Page - 1) * req.Paginate
		arg    = make(map[string]any)
		result = make([]Result, 0)
	)

	res.Paginate = req.Paginate
	res.Page = req.Page

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			ce.timezone_id,
			ce.community_id,
			ci.name AS city,
			st.name AS province,
			tz.tz_identifier,
			tz.gmt_offset,
			co.title AS community_name,
			c.title,
			c.acceptance_status,
			c.is_visible,
			ce.date_time,
			ce.price,
			c.image_url,
			c.created_at,
			c.updated_at
		FROM crowners c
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
	`

	if !req.WithSoftDeleted {
		query += ` AND c.deleted_at IS NULL`
	}

	if req.AcceptanceStat != "" {
		query += ` AND c.acceptance_status = :acceptance_status`
		arg["acceptance_status"] = req.AcceptanceStatInt
	}

	if req.IsVisible != "" {
		query += ` AND c.is_visible = :is_visible`
		arg["is_visible"] = req.IsVisible
	}

	if req.EventType == "personal" {
		query += ` AND ce.community_id IS NULL`
	} else if req.EventType == "community" {
		query += ` AND ce.community_id IS NOT NULL`
	}

	if req.Role != "admin" && req.Role != "superadmin" { // if not admin or superadmin
		// this query is for client
		// if user is not admin, then user_id is required (user role is client)
		// if client that login is not have this crowner,
		// then can't see this crowner if this crowner is not visible and not accepted
		// if client that login is have this crowner,
		// then can see this crowner if this crowner even if this crowner is not visible and not accepted
		query += ` AND 1 = (
			CASE
				WHEN c.user_id = :user_id THEN 1
				WHEN c.user_id != :user_id AND c.is_visible = TRUE AND c.acceptance_status = 2 THEN 1
				ELSE 0
			END
		)`

		if req.OnlyOwnerOccupied { // for client that act as owner
			query += "AND c.user_id = :user_id "
		}

		arg["user_id"] = req.UserId
	}

	if req.Title != "" {
		query += ` AND c.title ILIKE '%' || :title || '%'`
		arg["title"] = req.Title
	}

	if req.CommunityId != "" {
		query += ` AND ce.community_id = :community_id`
		arg["community_id"] = req.CommunityId
	}

	if req.TimezoneId != "" {
		query += ` AND ce.timezone_id = :timezone_id`
		arg["timezone_id"] = req.TimezoneId
	}

	if req.EventSchedule != "all" {
		if req.EventSchedule == "upcoming" {
			query += ` AND ce.date_time > NOW()`
		} else {
			query += ` AND ce.date_time < NOW()`
		}
	}

	if req.StartDate != "" && req.EndDate != "" {
		query += ` AND DATE(ce.date_time) BETWEEN :start_date AND :end_date`

		arg["start_date"] = req.StartDate
		arg["end_date"] = req.EndDate
	}

	if req.SortBy != "" {
		sortByMap := map[string]string{
			"title":       "c.title",
			"timezone_id": "ce.timezone_id",
			"date_time":   "ce.date_time",
			"price":       "ce.price",
		}

		if sortBy, ok := sortByMap[req.SortBy]; ok {
			query += ` ORDER BY ` + sortBy + ` ` + req.SortType
		} else {
			query += ` ORDER BY ce.date_time ` + req.SortType
		}
	}

	query += ` LIMIT :paginate OFFSET :offset`
	arg["paginate"] = req.Paginate
	arg["offset"] = offset

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListEvents failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &result, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListEvents failed to execute named context")
		return res, err
	}

	for _, item := range result {
		d := domain.EventResultList{
			Id:             item.Id,
			CityId:         item.CityId,
			ProvinceId:     item.ProvinceId,
			TimezoneId:     item.TimezoneId,
			CommunityId:    item.CommunityId,
			City:           item.City,
			Province:       item.Province,
			TzId:           item.TzId,
			GmtOffset:      item.GmtOffset,
			CommunityName:  item.CommunityName,
			Title:          item.Title,
			AcceptanceStat: item.AcceptanceStat,
			IsVisible:      item.IsVisible,
			Datetime:       item.Datetime,
			Price:          item.Price,
			ImgUrl:         item.ImgUrl,
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
		}

		res.Data = append(res.Data, d)
	}

	if len(res.Data) > 0 {
		res.TotalData = result[0].TotalData
	}

	res.CountTotalPage()
	return res, nil
}
