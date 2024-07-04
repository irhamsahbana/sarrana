package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/ports"
	"codebase-app/pkg/errmsg"
	"database/sql"
	"fmt"
	"strings"

	"codebase-app/internal/module/crowner/dto"
	"context"

	"codebase-app/internal/module/crowner/domain"

	"time"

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
			Lat           float64   `db:"latitude"`
			Lng           float64   `db:"longitude"`
			CommunityName *string   `db:"community_name"`
			DateTime      time.Time `db:"date_time"`
			Price         float64   `db:"price"`
			Slug          string    `db:"slug"`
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
			c.latitude,
			c.longitude,
			co.title AS community_name,
			ce.date_time,
			ce.price,
			c.slug,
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

	if req.EventType != "" {
		if req.EventType == "personal" {
			query += ` AND ce.community_id IS NULL`
		} else if req.EventType == "community" {
			query += ` AND ce.community_id IS NOT NULL`
		}
	}

	if req.LatStr != "" && req.LngStr != "" && req.RadStr != "" {
		query += ` AND ST_DWithin(c.coordinates, ST_GeographyFromText('SRID=4326;POINT(' || :lng || ' ' || :lat || ')'), :rad)`
		arg["lat"] = req.LatStr
		arg["lng"] = req.LngStr
		arg["rad"] = req.Rad * 1000 // convert km to m, because ST_DWithin uses meter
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

	if len(req.TagIds) > 0 {
		var tagIds string
		for i, tagId := range req.TagIds {
			tagIds += "'" + tagId + "'"
			if i < len(req.TagIds)-1 {
				tagIds += ","
			}
		}
		query += ` AND c.id IN (
			SELECT
				crowner_id
			FROM
				crowners_tags
			WHERE
				tag_id IN (` + tagIds + `)
		)
		`
		arg["tag_ids"] = req.TagIds
	}

	sortByMap := map[string]string{
		"latest": `ce.date_time ASC`,
		"oldest": `ce.date_time DESC`,
		"title":  `c.title ` + req.SortType,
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
			Latitude:      d.Lat,
			Longitude:     d.Lng,
			CommunityName: d.CommunityName,
			Datetime:      d.DateTime,
			Price:         d.Price,
			Slug:          d.Slug,
			ImgUrl:        d.ImageUrl,
			CreatedAt:     d.CreatedAt,
			UpdatedAt:     d.UpdatedAt,
		})

		res.TotalData = d.TotalData
	}

	res.CountTotalPage()

	return res, nil
}

func (c *crownerRepo) ListPublicEventTags(ctx context.Context, crownerIds []string) (map[string][]domain.EventResultTag, error) {
	type (
		dao struct {
			CrownerId string `db:"crowner_id"`
			TagId     string `db:"id"`
			TagName   string `db:"title"`
		}
	)

	var (
		res  = make(map[string][]domain.EventResultTag)
		data = make([]dao, 0)
	)

	query := `
		SELECT
			ct.crowner_id,
			t.id,
			t.title
		FROM
			crowners_tags ct
		LEFT JOIN
			tags t ON t.id = ct.tag_id
		WHERE
			ct.crowner_id IN (?)
	`
	query, args, err := sqlx.In(query, crownerIds)
	if err != nil {
		log.Error().Err(err).Any("payload", crownerIds).Msg("repository::crownerRepo-ListPublicEventTags failed to sqlx in")
		return res, err
	}

	query = c.db.Rebind(query)

	err = c.db.SelectContext(ctx, &data, query, args...)
	if err != nil {
		log.Error().Err(err).Any("payload", crownerIds).Msg("repository::crownerRepo-ListPublicEventTags failed to select context")
		return res, err
	}

	for _, d := range data {
		res[d.CrownerId] = append(res[d.CrownerId], domain.EventResultTag{
			CrownerId: d.CrownerId,
			TagResult: domain.TagResult{
				Id:    d.TagId,
				Title: d.TagName,
			},
		})
	}

	return res, nil
}

func (c *crownerRepo) DetailPublicEvent(ctx context.Context, req *dto.DetailPublicEventRequest) (dto.DetailPublicEventResponse, error) {
	var res = dto.DetailPublicEventResponse{}

	query := `
		SELECT
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			ce.community_id,
			co.title AS community_name,
			c.title,
			ci.name AS city,
			st.name AS province,
			tz.tz_identifier,
			tz.gmt_offset,
			c.address,
			c.latitude,
			c.longitude,
			c.about,
			c.image_url,
			ce.date_time,
			ce.price,
			c.slug,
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
			c.id = $1
			AND c.listing_type = 1
			AND c.deleted_at IS NULL
			AND ce.date_time >= NOW()
	`

	err := c.db.GetContext(ctx, &res, query, req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicEvent failed to get context")
			return res, errmsg.NewHttpErrors(404, errmsg.WithMessage("Event not found"))
		}

		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicEvent failed to get context")
		return res, err
	}

	if res.Price == 0 {
		res.PriceFormatted = "Free Event"
	} else {
		res.PriceFormatted = fmt.Sprintf("$%.2f", res.Price)
	}

	datetimeTime, err := time.Parse(time.RFC3339, res.DateTime)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicEvent failed to parse datetime")
		return res, err
	}
	res.DateTime = datetimeTime.Format(time.DateTime)

	res.Tags = make([]dto.EventPublicTag, 0)
	query = `
		SELECT
			t.id,
			t.title
		FROM
			crowners_tags ct
		LEFT JOIN
			tags t ON t.id = ct.tag_id
		WHERE
			ct.crowner_id = $1
	`

	err = c.db.SelectContext(ctx, &res.Tags, query, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailPublicEvent failed to select context")

		return res, err
	}

	return res, nil
}

func (c *crownerRepo) Dashboard(ctx context.Context, req *dto.DashboardRequest) (dto.DashboardResponse, error) {
	var (
		res = dto.DashboardResponse{}
	)

	res.Events = make([]dto.DashboardEvent, 0)
	res.CommunityEvents = make([]dto.DashboardEvent, 0)
	res.Communities = make([]dto.DashboardCommunity, 0)
	res.CommunityTutors = make([]dto.DashboardCommunityTutor, 0)

	if req.Events > 0 {
		query := `
			SELECT
				c.id,
				ci.id AS city_id,
				st.id AS province_id,
				c.title,
				ci.name AS city,
				st.name AS province,
				c.image_url,
				ce.price,
				ce.date_time,
				tz.gmt_offset,
				CASE
					WHEN c.acceptance_status = 1 THEN 'idle'
					WHEN c.acceptance_status = 2 THEN 'accepted'
					WHEN c.acceptance_status = 3 THEN 'rejected'
					ELSE 'unknown'
				END AS acceptance_status
			FROM
				crowners c
			LEFT JOIN
				crowners_event_listings ce ON ce.crowner_id = c.id
			LEFT JOIN
				timezones tz ON tz.id = ce.timezone_id
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 1
				AND ce.date_time >= NOW()
				AND ce.community_id IS NULL
				AND c.user_id = $1
			ORDER BY
				ce.date_time ASC
			LIMIT $2
		`

		rows, err := c.db.QueryxContext(ctx, query, req.UserId, req.Events)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to query row context")
			return res, err
		}

		for rows.Next() {
			var event dto.DashboardEvent

			err := rows.StructScan(&event)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to struct scan")
				return res, err
			}

			if event.Price == 0 {
				event.PriceFormatted = "Free Event"
			} else {
				event.PriceFormatted = fmt.Sprintf("$%.2f", event.Price)
			}

			t, err := time.Parse(time.RFC3339, event.DateTime)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to parse time")
				return res, err
			}
			event.DateTime = t.Format(time.DateTime)

			res.Events = append(res.Events, event)
		}
	}

	if req.CommunityEvents > 0 {
		query := `
			SELECT
				c.id,
				ci.id AS city_id,
				st.id AS province_id,
				c.title,
				ci.name AS city,
				st.name AS province,
				c.image_url,
				ce.price,
				ce.date_time,
				tz.gmt_offset,
				CASE
					WHEN c.acceptance_status = 1 THEN 'idle'
					WHEN c.acceptance_status = 2 THEN 'accepted'
					WHEN c.acceptance_status = 3 THEN 'rejected'
					ELSE 'unknown'
				END AS acceptance_status
			FROM
				crowners c
			LEFT JOIN
				crowners_event_listings ce ON ce.crowner_id = c.id
			LEFT JOIN
				timezones tz ON tz.id = ce.timezone_id
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 1
				AND ce.date_time >= NOW()
				AND ce.community_id IS NOT NULL
				AND c.user_id = $1
			ORDER BY
				ce.date_time ASC
			LIMIT $2
		`

		rows, err := c.db.QueryxContext(ctx, query, req.UserId, req.CommunityEvents)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to query row context")
			return res, err
		}

		for rows.Next() {
			var event dto.DashboardEvent
			err := rows.StructScan(&event)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to struct scan")
				return res, err
			}

			if event.Price == 0 {
				event.PriceFormatted = "Free Event"
			} else {
				event.PriceFormatted = fmt.Sprintf("$%.2f", event.Price)
			}

			t, err := time.Parse(time.RFC3339, event.DateTime)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to parse time")
				return res, err
			}
			event.DateTime = t.Format(time.DateTime)

			res.CommunityEvents = append(res.CommunityEvents, event)
		}
	}

	if req.Communities > 0 {
		query := `
			SELECT
				c.id,
				ci.id AS city_id,
				st.id AS province_id,
				c.title,
				ci.name AS city,
				st.name AS province,
				c.image_url,
				CASE
					WHEN c.acceptance_status = 1 THEN 'idle'
					WHEN c.acceptance_status = 2 THEN 'accepted'
					WHEN c.acceptance_status = 3 THEN 'rejected'
					ELSE 'unknown'
				END AS acceptance_status
			FROM
				crowners c
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 2
				AND c.user_id = $1
			LIMIT $2
		`

		rows, err := c.db.QueryxContext(ctx, query, req.UserId, req.Communities)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to query row context")
			return res, err
		}

		for rows.Next() {
			var community dto.DashboardCommunity
			err := rows.StructScan(&community)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to struct scan")
				return res, err
			}

			res.Communities = append(res.Communities, community)
		}
	}

	if req.CommunityTutors > 0 {
		query := `
			SELECT
				c.id,
				ci.id AS city_id,
				st.id AS province_id,
				c.title,
				ci.name AS city,
				st.name AS province,
				c.image_url,
				ct.hourly_rate,
				CASE
					WHEN c.acceptance_status = 1 THEN 'idle'
					WHEN c.acceptance_status = 2 THEN 'accepted'
					WHEN c.acceptance_status = 3 THEN 'rejected'
					ELSE 'unknown'
				END AS acceptance_status
			FROM
				crowners c
			LEFT JOIN
				crowners_community_tutor_listings ct ON ct.crowner_id = c.id
			LEFT JOIN
				cities ci ON ci.id = c.city_id
			LEFT JOIN
				states st ON st.id = ci.state_id
			WHERE
				c.deleted_at IS NULL
				AND c.listing_type = 3
				AND c.user_id = $1
			LIMIT $2
		`

		rows, err := c.db.QueryxContext(ctx, query, req.UserId, req.CommunityTutors)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to query row context")
			return res, err
		}

		for rows.Next() {
			var communityTutor dto.DashboardCommunityTutor
			err := rows.StructScan(&communityTutor)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-Dashboard failed to struct scan")
				return res, err
			}

			if communityTutor.HourlyRate == 0 {
				communityTutor.HourlyRateFormatted = "Free Tutor"
			} else {
				communityTutor.HourlyRateFormatted = fmt.Sprintf("$%.2f", communityTutor.HourlyRate)
			}

			res.CommunityTutors = append(res.CommunityTutors, communityTutor)
		}
	}

	return res, nil
}

func (c *crownerRepo) ListInterests(ctx context.Context, req *dto.ListInterestRequest) (dto.ListInterestResponse, error) {
	type (
		dao struct {
			TotalData int `db:"total_data"`
			dto.InterestItem
		}
	)
	var (
		res  = dto.ListInterestResponse{}
		data = make([]dao, 0)
		arg  = make(map[string]any)
	)
	res.Items = make([]dto.InterestItem, 0)
	res.Meta.Page = req.Page
	res.Meta.Paginate = req.Paginate

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			ci.name AS city,
			st.name AS province,
			c.title,
			CASE
				WHEN c.listing_type = 1 THEN 'events'
				WHEN c.listing_type = 2 THEN 'communities'
				WHEN c.listing_type = 3 THEN 'community_tutors'
				ELSE 'unknown'
			END AS listing_type
		FROM
			crowners_users_interests cui
		LEFT JOIN
			crowners c ON c.id = cui.crowner_id
		LEFT JOIN
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		WHERE
			cui.user_id = :user_id
			AND c.deleted_at IS NULL
	`
	arg["user_id"] = req.UserId

	if req.ListingType != "" {
		query += ` AND c.listing_type = :listing_type`
		arg["listing_type"] = req.ListingTypeInt
	}

	if req.Sort != "" {
		switch req.Sort {
		case "newest":
			query += ` ORDER BY cui.id DESC`
		case "oldest":
			query += ` ORDER BY cui.id ASC`
		}
	}

	query += ` LIMIT :paginate OFFSET :offset`
	arg["paginate"] = req.Paginate
	arg["offset"] = (req.Page - 1) * req.Paginate

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListInterests failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListInterests failed to select named context")
		return res, err
	}

	for _, d := range data {
		d.InterestItem.ListingTypeFormatted = strings.ReplaceAll(d.InterestItem.ListingType, "_", " ")
		res.Items = append(res.Items, d.InterestItem)
		res.Meta.TotalData = d.TotalData
	}

	res.Meta.CountTotalPage()

	return res, nil
}

func (c *crownerRepo) ToggleInterest(ctx context.Context, req *dto.ToggleInterestRequest) (bool, error) {
	type userInterestCheck struct {
		IsInterested bool       `db:"is_interested"`
		DeletedAt    *time.Time `db:"deleted_at"`
	}

	var (
		isInterested = false
		check        userInterestCheck
	)

	tx, err := c.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to begin transaction")
		return isInterested, err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to rollback transaction")
			}
		}
	}()

	queryLock := `SELECT 1 FROM crowners WHERE id = $1 FOR UPDATE` // to lock the row, so no other transaction can update it
	_, err = tx.ExecContext(ctx, queryLock, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to exec context")
		return isInterested, err
	}

	queryCheck := `
		SELECT
			EXISTS(SELECT 1 FROM crowners_users_interests WHERE crowner_id = $1 AND user_id = $2) AS is_interested,
			deleted_at
		FROM
			crowners
		WHERE
			id = $1
	`
	err = tx.GetContext(ctx, &check, queryCheck, req.Id, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to get context")
		return isInterested, err
	}

	if check.DeletedAt == nil && check.IsInterested { // if interested and not deleted
		queryDelete := `DELETE FROM crowners_users_interests WHERE crowner_id = $1 AND user_id = $2`
		_, err = tx.ExecContext(ctx, queryDelete, req.Id, req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to exec context")
			return isInterested, err
		}

		// decrement interest count
		queryDecrement := `UPDATE crowners SET interest_counter = interest_counter - 1 WHERE id = $1 AND DELETED_AT IS NULL AND interest_counter > 0`
		_, err = tx.ExecContext(ctx, queryDecrement, req.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to exec context")
			return isInterested, err
		}
	} else if check.DeletedAt == nil && !check.IsInterested { // if not interested and not deleted
		queryInsert := `INSERT INTO crowners_users_interests (id, crowner_id, user_id) VALUES ($1, $2, $3)`
		_, err = tx.ExecContext(ctx, queryInsert, ulid.Make().String(), req.Id, req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to exec context")
			return isInterested, err
		}

		// increment interest count
		queryIncrement := `UPDATE crowners SET interest_counter = interest_counter + 1 WHERE id = $1 AND DELETED_AT IS NULL`
		_, err = tx.ExecContext(ctx, queryIncrement, req.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to exec context")
			return isInterested, err
		}
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to commit transaction")
		return isInterested, err
	}

	return !check.IsInterested, nil
}

func (c *crownerRepo) ToggleEventRsvp(ctx context.Context, req *dto.ToggleEventRsvpRequest) (bool, error) {
	type userRsvpCheck struct {
		IsRsvp    bool       `db:"is_rsvp"`
		IsEvent   bool       `db:"is_event"`
		DeletedAt *time.Time `db:"deleted_at"`
	}

	var (
		isRsvp = false
		check  userRsvpCheck
	)

	tx, err := c.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleEventRsvp failed to begin transaction")
		return isRsvp, err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleEventRsvp failed to rollback transaction")
			}
		} else {
			err = tx.Commit()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleEventRsvp failed to commit transaction")
			}
		}
	}()

	queryLock := `SELECT 1 FROM crowners_event_listings WHERE crowner_id = $1 FOR UPDATE` // to lock the row, so no other transaction can update it
	_, err = tx.ExecContext(ctx, queryLock, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleEventRsvp failed to exec context")
		return isRsvp, err
	}

	queryCheck := `
		SELECT
			EXISTS(
				SELECT 1
				FROM
					crowners_event_rsvps cer
				LEFT JOIN
					crowners c ON c.id = cer.crowner_id
				WHERE
					c.id = $1 AND cer.user_id = $2
			) AS is_rsvp,
			CASE
				WHEN listing_type = 1 THEN TRUE
				ELSE FALSE
			END AS is_event,
			deleted_at
		FROM
			crowners
		WHERE
			id = $1
	`
	err = tx.GetContext(ctx, &check, queryCheck, req.Id, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleEventRsvp failed to get context")
		return isRsvp, err
	}

	if !check.IsEvent {
		err = errmsg.NewHttpErrors(400, errmsg.WithMessage("This is not an event"))
		return isRsvp, err
	}

	if check.DeletedAt == nil && check.IsRsvp { // if rsvp and not deleted
		queryDelete := `DELETE FROM crowners_event_rsvps WHERE crowner_id = $1 AND user_id = $2`
		_, err = tx.ExecContext(ctx, queryDelete, req.Id, req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleEventRsvp failed to exec context")
			return isRsvp, err
		}

		// decrement rsvp count
		queryDecrement := `UPDATE crowners_event_listings SET rsvp_counter = rsvp_counter - 1 WHERE crowner_id = $1 AND rsvp_counter > 0`
		_, err = tx.ExecContext(ctx, queryDecrement, req.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleEventRsvp failed to exec context")
			return isRsvp, err
		}

	} else if check.DeletedAt == nil && !check.IsRsvp { // if not rsvp and not deleted
		queryInsert := `INSERT INTO crowners_event_rsvps (id, crowner_id, user_id) VALUES ($1, $2, $3)`
		_, err = tx.ExecContext(ctx, queryInsert, ulid.Make().String(), req.Id, req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleEventRsvp failed to exec context")
			return isRsvp, err
		}

		// increment rsvp count
		queryIncrement := `UPDATE crowners_event_listings SET rsvp_counter = rsvp_counter + 1 WHERE crowner_id = $1`
		_, err = tx.ExecContext(ctx, queryIncrement, req.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleEventRsvp failed to exec context")
			return isRsvp, err
		}
	}

	return !check.IsRsvp, nil
}

func (c *crownerRepo) ListReservedEvents(ctx context.Context, req *dto.ListReservedEventRequest) (dto.ListReservedEventResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		dto.ListReservedItem
	}

	var (
		res  = dto.ListReservedEventResponse{}
		arg  = make(map[string]any)
		data = make([]dao, 0)
	)
	res.Items = make([]dto.ListReservedItem, 0)
	res.Meta.Page = req.Page
	res.Meta.Paginate = req.Paginate

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.city_id,
			ci.state_id AS province_id,
			ci.name AS city,
			st.name AS province,
			c.title,
			ce.date_time,
			tz.tz_identifier,
			tz.gmt_offset,
			c.image_url,
			c.created_at,
			c.updated_at
		FROM
			crowners_event_rsvps cer
		LEFT JOIN
			crowners c ON c.id = cer.crowner_id
		LEFT JOIN
			crowners_event_listings ce ON ce.crowner_id = c.id
		LEFT JOIN
			timezones tz ON tz.id = ce.timezone_id
		LEFT JOIN
			cities ci ON ci.id = c.city_id
		LEFT JOIN
			states st ON st.id = ci.state_id
		WHERE
			cer.user_id = :user_id
			AND c.listing_type = 1
			AND c.deleted_at IS NULL
	`

	arg["user_id"] = req.UserId

	if req.SortBy != "" {
		switch req.SortBy {
		case "newest":
			query += ` ORDER BY cer.id DESC`
		case "oldest":
			query += ` ORDER BY cer.id ASC`
		default:
			query += ` ORDER BY cer.id DESC`
		}
	}

	query += ` LIMIT :paginate OFFSET :offset`
	arg["paginate"] = req.Paginate
	arg["offset"] = (req.Page - 1) * req.Paginate

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListReservedEvents failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListReservedEvents failed to select named context")
		return res, err
	}

	for _, d := range data {
		datetimeTime, err := time.Parse(time.RFC3339, d.DateTime)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListReservedEvents failed to parse datetime")
			return res, err
		}
		d.DateTime = datetimeTime.UTC().Format(time.DateTime)

		res.Items = append(res.Items, d.ListReservedItem)
		res.Meta.TotalData = d.TotalData
	}
	res.Meta.CountTotalPage()

	return res, nil
}
