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

func (r *crownerRepo) CreatePubEvent(ctx context.Context, req *dto.CreatePubEventRequest) (domain.CreatePubEventResult, error) {
	var (
		res            domain.CreatePubEventResult
		crownerId      = ulid.Make().String()
		crownerEventId = ulid.Make().String()
		crowner        domain.Crowner
		crownerEvent   domain.CrownerEventListing
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-CreatePubEvent failed to begin transaction")
		return res, err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO crowners (
			id, city_id, user_id, listing_type, title, address, latitude, longitude, about, acceptance_status, is_visible, image_url, image_filename
		) VALUES (
			:id, :city_id, :user_id, :listing_type, :title, :address, :latitude, :longitude, :about, :acceptance_status, :is_visible, :image_url, :image_filename
		) RETURNING *
	`

	crowner.Id = crownerId
	crowner.CityId = req.CityId
	crowner.UserId = req.UserId
	crowner.ListingType = domain.ListingTypeEvent
	crowner.Title = req.Title
	crowner.Address = req.Address
	crowner.Lat = req.Lat
	crowner.Long = req.Long
	crowner.About = req.About
	crowner.AcceptanceStat = domain.AcceptanceStatusIdle
	crowner.IsVisible = true
	crowner.ImgUrl = req.ImgUrl
	crowner.ImgFilename = req.ImgFilename

	nstmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.QueryRowxContext(ctx, crowner).StructScan(&crowner)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to execute named context")
		return res, err
	}

	query = `
		INSERT INTO crowners_event_listings (
			id, crowner_id, user_id, community_id, timezone_id, date_time, price
		) VALUES (
			:id, :crowner_id, :user_id, :community_id, :timezone_id, :date_time, :price
		) RETURNING *
	`

	layout := "2006-01-02T15:04:05Z" // Adjust the layout according to your datetime format
	parsedDatetime, err := time.Parse(layout, req.Datetime)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to parse datetime")
		return res, err
	}
	crownerEvent.Id = crownerEventId
	crownerEvent.CrownerId = crownerId
	crownerEvent.UserId = req.UserId
	crownerEvent.CommunityId = req.CommunityId
	crownerEvent.TimezoneId = req.TimezoneId
	crownerEvent.Datetime = parsedDatetime
	crownerEvent.Price = req.Price

	nstmt2, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to prepare named context")
		return res, err
	}
	defer nstmt2.Close()

	err = nstmt2.QueryRowxContext(ctx, crownerEvent).StructScan(&crownerEvent)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to execute named context")
		return res, err
	}

	// bulk insert tags
	if len(req.Tags) > 0 {
		query = `
			INSERT INTO crowners_tags (id, crowner_id, tag_id) VALUES (:id, :crowner_id, :tag_id)
		`

		tagMaps := make([]map[string]interface{}, 0)
		for _, tagId := range req.Tags {
			tagMaps = append(tagMaps, map[string]any{
				"id":         ulid.Make().String(),
				"crowner_id": crownerId,
				"tag_id":     tagId,
			})
		}

		_, err = tx.NamedExecContext(ctx, query, tagMaps)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to bulk insert tags")
			return res, err
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to commit transaction")
		return res, err
	}

	res.Crowner = crowner
	res.Detail = crownerEvent

	return res, nil
}

func (r *crownerRepo) ListPubEvents(ctx context.Context, req *dto.ListPubEventRequest) (domain.PubEventsResult, error) {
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
		res    = domain.PubEventsResult{}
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
			c.user_id = :user_id
	`

	arg["user_id"] = req.UserId

	if req.Title != "" {
		query += ` AND c.title ILIKE '%' || :title || '%'`
		arg["title"] = req.Title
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
		// query += ` AND DATE(ce.date_time) >= :start_date AND DATE(ce.date_time) <= :end_date`
		// cange to between
		query += ` AND DATE(ce.date_time) BETWEEN :start_date AND :end_date`

		arg["start_date"] = req.StartDate
		arg["end_date"] = req.EndDate
	}

	if req.EventType != "" {
		if req.EventType == "personal" {
			query += ` AND ce.community_id IS NULL`
		} else if req.EventType == "community" {
			query += ` AND ce.community_id IS NOT NULL`
		}
	}

	if !req.WithSoftDeleted {
		query += ` AND c.deleted_at IS NULL`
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
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListPubEvents failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &result, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListPubEvents failed to execute named context")
		return res, err
	}

	for _, item := range result {
		d := domain.PubEventResultList{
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
