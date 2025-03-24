package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/gosimple/slug"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

var _ ports.BusinessPublicRepository = &businessPublic{}

type businessPublic struct {
	db *sqlx.DB
}

func NewBusinessPublicRepository() *businessPublic {
	return &businessPublic{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r businessPublic) GetRegistry(ctx context.Context, req *entity.GetPublicRegistryReq) (entity.GetPublicRegistryResp, error) {
	var res entity.GetPublicRegistryResp

	query := `
		SELECT
			b.id,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN b.name
				ELSE u.username
			END AS cmp_name,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN b.phone_number
				ELSE NULL
			END AS phone_number,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN u.email
				ELSE NULL
			END AS email,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN TRUE
				ELSE FALSE
			END AS is_company,
			b.rating,
			b.total_reviews,
			b.image_url,
			b.latitude,
			b.longitude,
			b.about,
			c.name as city,
			st.name as province,
			u.id AS user_id,
			s.name as service_name
		FROM businesses b
		JOIN users u ON b.user_id = u.id
		JOIN cities c ON b.city_id = c.id
		JOIN states st ON c.state_id = st.id
		LEFT JOIN business_services s ON b.service_id = s.id
		WHERE
			b.id = ?
			AND b.deleted_at IS NULL
			AND b.acceptance_status = 'approved'
	`

	err := r.db.GetContext(ctx, &res, r.db.Rebind(query), req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::GetRegistry - no rows found")
			return res, errmsg.NewHttpErrors(404).Message("Business not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::GetRegistry - failed to get context")
		return res, err
	}

	return res, nil
}

func (r businessPublic) GetListings(ctx context.Context, req *entity.GetPublicListingsReq) (entity.GetPublicListingsResp, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.PublicListingItem
		Distance float64 `db:"distance"`
	}

	type lbooster struct {
		ListingId string `db:"listing_id"`
		Code      string `db:"code"`
	}

	var (
		res        entity.GetPublicListingsResp
		listingIds = make([]string, 0, req.Paginate)
		data       = make([]dao, 0, req.Paginate)
		args       = make([]any, 0, 10)
	)
	res.Items = make([]entity.PublicListingItem, 0)

	query := `
		WITH listing_boosts AS (
			SELECT
				lb.listing_id,
				BOOL_OR(b.code = 'color') AS is_boost_color,
				BOOL_OR(b.code = 'uplifter') AS is_boost_uplift,
				BOOL_OR(b.code = 'premium') AS is_boost_premium
			FROM
				business_listing_boosters lb
			JOIN
				business_boosters b ON lb.booster_id = b.id
			GROUP BY
				lb.listing_id
		)
		SELECT
			COUNT(*) OVER() AS total_data,
			l.id,
			b.id AS business_id,
			l.title,
			l.image_url,
			l.description,
			CASE
				WHEN l.price = 0 THEN 'Ask for price'
				ELSE TO_CHAR(l.price, 'FM9999999999990.00')
			END AS price,
			REPLACE(l.payment_type, '_', ' ') as payment_type,
			ci.name AS city,
			st.name AS province,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN b.name
				ELSE u.username
			END AS cmp_name,
			b.image_url AS cmp_image_url,
			b.rating,
			b.total_reviews,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN TRUE
				ELSE FALSE
			END AS is_company,
			ST_Distance(
				ST_GeographyFromText('SRID=4326;POINT(' || ? || ' ' || ? || ')'),
				l.coordinates
			) / 1000 AS distance,
			l.color_hexadecimal

		FROM
			business_listings l
		JOIN
			businesses b ON l.business_id = b.id
		JOIN
			users u ON b.user_id = u.id
		JOIN
			cities ci ON l.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		LEFT JOIN
			listing_boosts lb ON l.id = lb.listing_id
		WHERE
			l.deleted_at IS NULL
			AND l.acceptance_status = 'published'
			AND l.is_edited = FALSE
			AND l.end_date >= NOW()
			AND (
				CASE
					WHEN b.license_url IS NOT NULL
					THEN TRUE
					ELSE
						CASE
							WHEN b.phone_number_verified_at IS NOT NULL
							THEN TRUE
							ELSE FALSE
						END
				END
			)
	`
	args = append(args, req.LngStr, req.LatStr)

	if req.Keyword != "" {
		query += ` AND (
			keyword_tsvector @@ plainto_tsquery(?) OR
			keyword_tsvector @@ to_tsquery('english', ?)
		)
		`
		args = append(args, req.Keyword, pkg.FormatKeywords(req.Keyword))
	}

	if req.Title != "" {
		query += " AND l.title ILIKE ?"
		args = append(args, "%"+req.Title+"%")
	}

	if req.ServiceId != "" {
		query += " AND l.service_id = ?"
		args = append(args, req.ServiceId)
	}

	if req.CityId != "" {
		query += " AND l.city_id = ?"
		args = append(args, req.CityId)
	}

	if req.Provider != "" {
		if req.Provider == "company" {
			query += " AND b.license_url IS NOT NULL"
		} else {
			query += " AND b.license_url IS NULL"
		}
	}

	if req.LatStr != "" && req.LngStr != "" && req.RadStr != "" && req.Location == "local" {
		query += ` AND ST_DWithin(l.coordinates, ST_GeographyFromText('SRID=4326;POINT(' || ? || ' ' || ? || ')'), ?)`
		args = append(args, req.LngStr, req.LatStr, req.Rad*1000)
	}

	orderMap := map[string]string{
		"asc":  "ASC",
		"desc": "DESC",
	}

	// Sorting logic with boosters
	query += `
		ORDER BY
			COALESCE(lb.is_boost_premium, FALSE) DESC,
			COALESCE(lb.is_boost_uplift, FALSE) DESC,
			distance ASC
	`

	if req.SortBy == "title" {
		query += ", l.title " + orderMap[req.SortType]
	} else if req.SortBy == "latest" {
		query += ", l.updated_at DESC"
	} else if req.SortBy == "oldest" {
		query += ", l.updated_at ASC"
	}

	query += " LIMIT ? OFFSET ?"
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListings - failed to select context")
		return res, err
	}

	for _, d := range data {
		listingIds = append(listingIds, d.Id)
		d.Slug = slug.Make(d.Title)
		d.PublicListingItem.Distance = formatDistance(d.Distance)
		res.Items = append(res.Items, d.PublicListingItem)

		res.Items[len(res.Items)-1].Boosters = make([]string, 0)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	if len(listingIds) > 0 {
		query := `
			SELECT
				lb.listing_id,
				b.code
			FROM
				business_listing_boosters lb
			JOIN
				business_boosters b ON lb.booster_id = b.id
			WHERE lb.listing_id IN (?)
		`
		query, argsIn, err := sqlx.In(query, listingIds)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::GetListings - failed to select context")
			return res, err
		}

		var boosters []lbooster
		err = r.db.SelectContext(ctx, &boosters, r.db.Rebind(query), argsIn...)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::GetListings - failed to select context")
			return res, err
		}

		for i := range res.Items {
			for _, b := range boosters {
				if res.Items[i].Id == b.ListingId {
					res.Items[i].Boosters = append(res.Items[i].Boosters, b.Code)

					if b.Code == "color" {
						res.Items[i].IsBoostColor = true
					}
					if b.Code == "uplifter" {
						res.Items[i].IsBoostUplift = true
					}
					if b.Code == "premium" {
						res.Items[i].IsBoostColor = true
						res.Items[i].IsBoostUplift = true
						res.Items[i].IsBoostSize = true
					}
				}
			}
		}
	}

	return res, nil
}

func formatDistance(distance float64) string {
	if distance < 2.0 {
		return "less than 2KM"
	}
	return fmt.Sprintf("%.2fKM", distance)
}

func (r businessPublic) GetListing(ctx context.Context, req *entity.GetPublicListingReq) (entity.GetPublicListingResp, error) {
	var res entity.GetPublicListingResp
	query := `
		SELECT
			l.id,
			l.title,
			l.service_id,
			CASE
				WHEN l.price = 0 THEN 'Ask for price'
				ELSE TO_CHAR(l.price, 'FM9999999999990.00')
			END AS price,
			REPLACE(l.payment_type, '_', ' ') as payment_type,
			l.image_url,
			l.hashtags,
			l.description,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN b.name
				ELSE u.username
			END AS cmp_name,
			b.id AS cmp_id,
			b.image_url AS cmp_image_url,
			b.about as cmp_about,
			b.rating,
			b.total_reviews,
			ci.name AS city,
			st.name AS province,
			l.latitude,
			l.longitude,
			ST_Distance(
				ST_GeographyFromText('SRID=4326;POINT(' || ? || ' ' || ? || ')'),
				l.coordinates
			) / 1000 AS distance,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN b.phone_number
				ELSE NULL
			END AS phone,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN u.email
				ELSE NULL
			END AS email,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN TRUE
				ELSE FALSE
			END AS is_company,
			s.name AS service_name,
			l.click_counter as total_visit
		FROM
			business_listings l
		JOIN
			cities ci ON l.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		JOIN
			businesses b ON l.business_id = b.id
		LEFT JOIN
			business_services s ON l.service_id = s.id
		JOIN
			users u ON b.user_id = u.id
		WHERE
			l.id = ?
			AND l.acceptance_status = 'published'
			AND l.is_edited = FALSE
			AND l.end_date >= NOW()
	`

	err := adapter.Adapters.CrownersPostgres.GetContext(ctx, &res, r.db.Rebind(query), req.LngStr, req.LatStr, req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::GetListing - no rows found")
			return res, errmsg.NewHttpErrors(404).Message("Listing not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListing - failed to get context")
		return res, err
	}

	res.Slug = slug.Make(res.Title)

	return res, nil
}

func (r *businessPublic) GetRelatedListings(ctx context.Context, req *entity.GetPublicRelatedListingsReq) (entity.GetPublicListingsResp, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.PublicListingItem
	}

	type lbooster struct {
		ListingId string `db:"listing_id"`
		Code      string `db:"code"`
	}

	var (
		res        entity.GetPublicListingsResp
		listingIds = make([]string, 0, req.Paginate)
		data       = make([]dao, 0, req.Paginate)
		args       = make([]any, 0, 10)
	)
	res.Items = make([]entity.PublicListingItem, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			l.id,
			b.id AS business_id,
			l.title,
			l.image_url,
			l.description,
			CASE
				WHEN l.price = 0 THEN 'Ask for price'
				ELSE TO_CHAR(l.price, 'FM9999999999990.00')
			END AS price,
			REPLACE(l.payment_type, '_', ' ') as payment_type,
			ci.name AS city,
			st.name AS province,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN b.name
				ELSE u.username
			END AS cmp_name,
			b.image_url AS cmp_image_url,
			b.rating,
			b.total_reviews,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN TRUE
				ELSE FALSE
			END AS is_company,
			ST_Distance(
				ST_GeographyFromText('SRID=4326;POINT(' || ? || ' ' || ? || ')'),
				l.coordinates
			) / 1000 AS distance

		FROM
			business_listings l
		JOIN
			businesses b ON l.business_id = b.id
		JOIN
			users u ON b.user_id = u.id
		JOIN
			cities ci ON l.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		WHERE
			l.deleted_at IS NULL
			AND l.acceptance_status = 'published'
			AND l.is_edited = FALSE
			AND l.end_date >= NOW()
	`
	args = append(args, req.LngStr, req.LatStr)

	// only listing id or business id, not both
	if (req.ListingId != "" && req.BusinessId != "") || (req.ListingId == "" && req.BusinessId == "") {
		return res, errmsg.NewHttpErrors(400).Message("Either listing id or business id must be provided")
	}

	if req.ListingId != "" {
		query += " AND l.id != ?"
		args = append(args, req.ListingId)
	}

	if req.BusinessId != "" {
		req.LatStr = ""
		req.LngStr = ""
		req.RadStr = ""

		query += " AND b.id = ?"
		args = append(args, req.BusinessId)
	}

	if req.Title != "" {
		query += " AND l.title ILIKE ?"
		args = append(args, "%"+req.Title+"%")
	}

	if req.CityId != "" {
		query += " AND l.city_id = ?"
		args = append(args, req.CityId)
	}

	if req.Provider != "" {
		if req.Provider == "company" {
			query += " AND b.license_url IS NOT NULL"
		} else {
			query += " AND b.license_url IS NULL"
		}
	}

	if req.LatStr != "" && req.LngStr != "" && req.RadStr != "" {
		query += ` AND ST_DWithin(l.coordinates, ST_GeographyFromText('SRID=4326;POINT(' || ? || ' ' || ? || ')'), ?)`
		args = append(args, req.LngStr, req.LatStr, req.Rad*1000)
	}

	orderMap := map[string]string{
		"asc":  "ASC",
		"desc": "DESC",
	}

	if req.SortBy == "title" {
		query += " ORDER BY l.title " + orderMap[req.SortType]
	}

	if req.SortBy == "latest" {
		query += " ORDER BY l.updated_at DESC"
	}

	if req.SortBy == "oldest" {
		query += " ORDER BY l.updated_at ASC"
	}

	query += " LIMIT ? OFFSET ?"
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetRelatedListings - failed to select context")
		return res, err
	}

	for _, d := range data {
		listingIds = append(listingIds, d.Id)
		d.Slug = slug.Make(d.Title)
		res.Items = append(res.Items, d.PublicListingItem)
		res.Items[len(res.Items)-1].Boosters = make([]string, 0)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	if len(listingIds) > 0 {
		query := `
			SELECT
				lb.listing_id,
				b.code
			FROM
				business_listing_boosters lb
			JOIN
				business_boosters b ON lb.booster_id = b.id
			WHERE lb.listing_id IN (?)
		`
		query, argsIn, err := sqlx.In(query, listingIds)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::GetRelatedListings - failed to select context")
			return res, err
		}

		var boosters []lbooster
		err = r.db.SelectContext(ctx, &boosters, r.db.Rebind(query), argsIn...)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::GetRelatedListings - failed to select context")
			return res, err
		}

		for i := range res.Items {
			for _, b := range boosters {
				if res.Items[i].Id == b.ListingId {
					res.Items[i].Boosters = append(res.Items[i].Boosters, b.Code)
				}
				// if b.Code == "color" {
				// 	res.Items[i].IsBoostColor = true
				// }
			}

			// *TODO, change after booster implemented
			res.Items[i].IsBoostColor = time.Now().UnixNano()%2 == 0
			res.Items[i].IsBoostSize = time.Now().UnixNano()%2 == 0
		}
	}

	return res, nil

}

func (r *businessPublic) GetSimillarListings(ctx context.Context, req *entity.GetPublicSimillarListingsReq) (entity.GetPublicSimillarListingsResp, error) {
	var (
		res  entity.GetPublicSimillarListingsResp
		data = make([]entity.PublicSimillarListing, 0)
	)
	res.Items = make([]entity.PublicSimillarListing, 0)

	query := `
		WITH selected_listing AS (
			SELECT
				embedding
			FROM
				business_listings
			WHERE
				id = ?
		)
		SELECT
			l.id,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN b.name
				ELSE u.username
			END AS cmp_name,
			b.image_url AS cmp_image_url,
			b.rating,
			b.total_reviews,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN TRUE
				ELSE FALSE
			END AS is_company,
			b.id AS business_id,
			l.title,
			l.description,
			l.image_url,
			CASE
				WHEN l.price = 0 THEN 'Ask for price'
				ELSE TO_CHAR(l.price, 'FM9999999999990.00')
			END AS price,
			ci.name AS city,
			st.name AS province,
			l.embedding <=> (SELECT embedding FROM selected_listing) AS similarity
		FROM
			business_listings l
		JOIN
			businesses b ON l.business_id = b.id
		JOIN
			users u ON b.user_id = u.id
		JOIN
			cities ci ON l.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		WHERE
			l.id != ?
			AND l.acceptance_status = 'published'
			AND l.is_edited = FALSE
			AND l.end_date >= NOW()
	`

	querySimillary := query + `
		ORDER BY
			similarity
		LIMIT 10
	`

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(querySimillary), req.Id, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetSimillarListings - failed to select context")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d)
		res.Items[len(res.Items)-1].Slug = slug.Make(d.Title)
	}

	// if no simillar listing found, get the most popular listing
	if len(res.Items) > 0 {
		return res, nil
	}

	query = query + `
		ORDER BY
			l.click_counter DESC
		LIMIT 10
	`

	err = r.db.SelectContext(ctx, &data, r.db.Rebind(query), req.Id, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetSimillarListings - failed to select context")
		return res, err
	}

	return res, nil
}
