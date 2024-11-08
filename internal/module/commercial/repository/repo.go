package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

var _ ports.CommercialRepository = &commercialRepo{}

type commercialRepo struct {
	db             *sqlx.DB
	emailPublisher jetstream.Publisher
}

func NewCommercialRepository() *commercialRepo {
	return &commercialRepo{
		db:             adapter.Adapters.CrownersPostgres,
		emailPublisher: adapter.Adapters.EmailPublisher,
	}
}

func (r *commercialRepo) GetCommercialServices(ctx context.Context, req *entity.GetCommercialServicesReq) ([]entity.CommercialService, error) {
	var result = make([]entity.CommercialService, 0)

	query := `
		SELECT
			*
		FROM
			commercial_services
		WHERE
		 	1 = 1
	`

	if req.IsAccepted {
		query += `
			AND is_accepted = TRUE
			ORDER BY name ASC
		`
	} else {
		query += `
			ORDER BY name ASC
		`
	}

	err := r.db.SelectContext(ctx, &result, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetCommercialServices - Failed to query")
		return nil, err
	}

	return result, nil
}

func (r *commercialRepo) CreateCommercialListing(ctx context.Context, req *entity.CreateCommListingReq) error {
	query := `
		INSERT INTO commercial_listings (
			id,
			commercial_id,
			city_id,
			title,
			description,
			latitude,
			longitude,
			image_url,
			image_filename
		) VALUES (?, (SELECT id FROM commercials WHERE user_id = ?),
		 ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query),
		ulid.Make().String(),
		req.UserId,
		req.CityId,
		req.Title,
		req.Description,
		req.Latitude,
		req.Longitude,
		req.ImgURL,
		req.ImgFilename,
	)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateCommercialListing - Failed to insert")
		return err
	}

	return nil
}

func (r *commercialRepo) GetCommercialListings(ctx context.Context, req *entity.GetCommercialListingsReq) (entity.GetCommercialListingsRes, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.CommercialItem
	}

	var (
		res  entity.GetCommercialListingsRes
		data = make([]dao, 0)
		args = make([]interface{}, 0)
	)
	res.Items = make([]entity.CommercialItem, 0)

	query := `
		WITH user_role AS (
			SELECT
				r.name
			FROM
				users u
			JOIN
				roles r ON u.role_id = r.id
			WHERE
				u.id = ?
		)
		SELECT
			COUNT(*) OVER() AS total_data,
			cl.id,
			cl.title,
			ci.name AS city,
			st.name AS province,
			cl.acceptance_status,
			cl.is_published,
			cl.image_url,
			cl.created_at,
			CASE
				WHEN ur.name = 'admin' OR ur.name = 'superadmin' THEN cm.name
				ELSE NULL
			END AS commercial_name
			-- TO_CHAR(cl.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at
		FROM
			commercial_listings cl
		JOIN
			commercials cm ON cl.commercial_id = cm.id
		JOIN
			user_role ur ON 1 = 1
		JOIN
			cities ci ON cl.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		WHERE
			cl.deleted_at IS NULL
	`
	args = append(args, req.UserId)

	if req.Role != "admin" && req.Role != "superadmin" {
		query += ` AND cm.user_id = ?`
		args = append(args, req.UserId)
	}

	if req.AcceptanceStatus != "all" {
		query += ` AND cl.acceptance_status = ?`
		args = append(args, req.AcceptanceStatus)
	}

	if req.IsPublished != "all" {
		query += ` AND cl.is_published = ?`
		args = append(args, req.IsPublished == "true")
	}

	if req.CommercialName != "" {
		query += ` AND cm.name ILIKE ?`
		args = append(args, "%"+req.CommercialName+"%")
	}

	if req.Title != "" {
		query += ` AND cl.title ILIKE ?`
		args = append(args, "%"+req.Title+"%")
	}

	sortByMap := map[string]string{
		"created_at": "cl.created_at",
		"title":      "cl.title",
	}

	query += ` ORDER BY ` + sortByMap[req.SortBy] + ` ` + req.SortType + ` LIMIT ? OFFSET ?`
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetCommercialListings - Failed to query")
		return entity.GetCommercialListingsRes{}, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.CommercialItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (r *commercialRepo) GetCommercialListing(ctx context.Context, req *entity.GetCommercialListingReq) (entity.GetCommercialListingRes, error) {
	var (
		res  entity.GetCommercialListingRes
		args = make([]any, 0)
	)

	query := `
		WITH user_role AS (
			SELECT
				r.name
			FROM
				users u
			JOIN
				roles r ON u.role_id = r.id
			WHERE
				u.id = ?
		)
		SELECT
			cl.id,
			cl.title,
			cl.description,
			ci.id AS city_id,
			ci.name AS city,
			st.id AS province_id,
			st.name AS province,
			cl.latitude,
			cl.longitude,
			cl.is_published,
			cl.image_url,
			cl.acceptance_status,
			cl.image_filename,
			cm.service_id,
			cs.name AS service_name,
			cs.is_accepted,
			CASE
				WHEN ur.name = 'admin' OR ur.name = 'superadmin' THEN cm.name
				ELSE NULL
			END AS commercial_name,
			CASE
				WHEN ur.name = 'admin' OR ur.name = 'superadmin' THEN cm.id
				ELSE NULL
			END AS commercial_id
		FROM
			commercial_listings cl
		JOIN
			commercials cm ON cl.commercial_id = cm.id
		JOIN
			user_role ur ON 1 = 1
		JOIN
			commercial_services cs ON cm.service_id = cs.id
		JOIN
			cities ci ON cl.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
		WHERE
			cl.id = ?
			AND cl.deleted_at IS NULL
	`
	args = append(args, req.UserId, req.Id)

	if req.Role != "admin" && req.Role != "superadmin" {
		query += ` AND cm.user_id = ?`
		args = append(args, req.UserId)
	}

	err := r.db.GetContext(ctx, &res, r.db.Rebind(query), args...)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::GetCommercialListing - Commercial listing not found")
			return res, errmsg.NewHttpErrors(404).Message("Commercial listing not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::GetCommercialListing - Failed to query")
		return res, err
	}

	return res, nil
}

func (r *commercialRepo) TogglePublishCommListing(ctx context.Context, req *entity.ToggleCommListingPublishmentReq) (entity.ToggleCommListingPublishmentRes, error) {
	var res entity.ToggleCommListingPublishmentRes
	var IsPublished bool
	query := `
		UPDATE commercial_listings
		SET is_published = NOT is_published
		FROM
			commercials
		WHERE
			commercial_listings.commercial_id = commercials.id
			AND commercials.user_id = ?
			AND commercial_listings.id = ?
		RETURNING commercial_listings.is_published
	`

	err := r.db.QueryRowxContext(ctx, r.db.Rebind(query), req.UserId, req.Id).Scan(&IsPublished)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::TogglePublishCommListing - Failed to query")
		return res, err
	}

	if IsPublished {
		res.Message = "Your listing has been published"
	} else {
		res.Message = "Your listing has been unpublished"
	}

	return res, nil
}

func (r *commercialRepo) DeleteCommercialListing(ctx context.Context, req *entity.DeleteCommListingReq) error {
	query := `
		UPDATE commercial_listings
		SET deleted_at = NOW()
		FROM
			commercials
		WHERE
			commercial_listings.commercial_id = commercials.id
			AND commercials.user_id = ?
			AND commercial_listings.id = ?
			AND commercial_listings.deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.UserId, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteCommercialListing - Failed to delete")
		return err
	}

	return nil
}

func (r *commercialRepo) UpdateAcceptanceStatus(ctx context.Context, req *entity.UpdateAcceptanceStatusReq) error {
	query := `
		UPDATE commercial_listings
		SET acceptance_status = ?
		WHERE
			id = ?
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.AcceptanceStatus, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateAcceptanceStatus - Failed to update")
		return err
	}

	return nil
}

func (r *commercialRepo) UpdateCommercialListing(ctx context.Context, req *entity.UpdateCommListingReq) error {
	var (
		args = make([]interface{}, 0)
	)

	query := `
		UPDATE commercial_listings
		SET
			title = ?,
			description = ?,
			city_id = ?,
			latitude = ?,
			longitude = ?,
	`
	args = append(args, req.Title, req.Desc, req.CityId, req.Lat, req.Lon)

	if req.Img != "" {
		query += `
			image_url = ?,
			image_filename = ?,
		`

		args = append(args, req.Img, req.ImgFilename)
	}

	query += `
			acceptance_status = 'idle',
			updated_at = NOW()
		WHERE
			id = ?
	`
	args = append(args, req.Id)

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), args...)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateCommercialListing - Failed to update")
		return err
	}

	return nil
}
