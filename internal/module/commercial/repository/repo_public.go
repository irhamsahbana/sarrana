package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/gosimple/slug"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

var _ ports.CommercialPublicRepository = &commercialPublic{}

type commercialPublic struct {
	db *sqlx.DB
}

func NewCommercialPublicRepository() *commercialPublic {
	return &commercialPublic{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r *commercialPublic) GetListings(ctx context.Context, req *entity.GetPublicListingsReq) (entity.GetPublicListingsRes, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.PublicListingItem
	}

	var (
		res  entity.GetPublicListingsRes
		data = make([]dao, 0)
		args = make([]interface{}, 0)
	)
	res.Items = make([]entity.PublicListingItem, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			cl.id,
			cl.title,
			cl.image_url,
			cs.name AS service_name,
			ci.name AS city,
			st.name AS province
		FROM
			commercial_listings cl
		JOIN
			commercials cm ON cl.commercial_id = cm.id
		JOIN
			commercial_services cs ON cm.service_id = cs.id
		JOIN
			cities ci ON cl.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		WHERE
			cl.deleted_at IS NULL
			AND cl.acceptance_status = 'accepted'
			AND cl.is_edited = FALSE
			AND cl.end_date >= NOW()
	`

	if req.Title != "" {
		query += " AND cl.title ILIKE ?"
		args = append(args, "%"+req.Title+"%")
	}

	if req.CityId != "" {
		query += " AND cl.city_id = ?"
		args = append(args, req.CityId)
	}

	if req.ServiceId != "" {
		query += " AND cm.service_id = ?"
		args = append(args, req.ServiceId)
	}

	if req.LatStr != "" && req.LngStr != "" && req.RadStr != "" {
		query += ` AND ST_DWithin(cl.coordinates, ST_GeographyFromText('SRID=4326;POINT(' || ? || ' ' || ? || ')'), ?)`
		args = append(args, req.LngStr, req.LatStr, req.Rad*1000)
	}

	orderMap := map[string]string{
		"asc":  "ASC",
		"desc": "DESC",
	}

	if req.SortBy == "title" {
		query += " ORDER BY cl.title " + orderMap[req.SortType]
	}

	if req.SortBy == "latest" {
		query += " ORDER BY cl.updated_at DESC"
	}

	if req.SortBy == "oldest" {
		query += " ORDER BY cl.updated_at ASC"
	}

	query += " LIMIT ? OFFSET ?"
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListings - failed to select context")
		return res, err
	}

	for _, d := range data {
		d.Slug = slug.Make(d.Title)
		res.Items = append(res.Items, d.PublicListingItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (r *commercialPublic) GetListing(ctx context.Context, req *entity.GetPublicListingReq) (entity.GetPublicListingRes, error) {
	var res entity.GetPublicListingRes
	query := `
		SELECT
			cl.id,
			cl.title,
			ci.name AS city,
			st.name AS province,
			cl.image_url,
			cl.latitude,
			cl.longitude,
			cl.description,
			cm.name AS commercial_name,
			cm.image_url AS commercial_image_url,
			cs.name AS service_name,
			cm.about
		FROM
			commercial_listings cl
		JOIN
			commercials cm ON cl.commercial_id = cm.id
		JOIN
			commercial_services cs ON cm.service_id = cs.id
		JOIN
			cities ci ON cl.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		WHERE
			cl.id = ?
			AND cl.acceptance_status = 'accepted'
			AND cl.is_edited = FALSE
			AND cl.end_date >= NOW()
	`

	err := adapter.Adapters.CrownersPostgres.GetContext(ctx, &res, r.db.Rebind(query), req.Id)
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

func (r *commercialPublic) GetSearch(ctx context.Context, req *entity.GetPublicSearchReq) ([]entity.GetPublicSearchResp, error) {
	var res []entity.GetPublicSearchResp = make([]entity.GetPublicSearchResp, 0)
	query := `
		SELECT
			cl.id,
			cl.title,
			cl.image_url,
			ci.name AS city,
			st.name AS province,
			cs.name AS service_name,
			cm.name AS commercial_name
		FROM
			commercial_listings cl
		JOIN
			cities ci ON cl.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		JOIN
			commercials cm ON cl.commercial_id = cm.id
		JOIN
			commercial_services cs ON cm.service_id = cs.id
		WHERE
			cl.title ILIKE ?
			AND cl.acceptance_status = 'accepted'
			AND cl.is_edited = FALSE
			AND cl.end_date >= NOW()
		LIMIT 6
	`

	err := r.db.SelectContext(ctx, &res, r.db.Rebind(query), "%"+req.Query+"%")
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetSearch - failed to select context")
		return res, err
	}

	for i := range res {
		res[i].Slug = slug.Make(res[i].Title)
	}

	return res, nil
}
