package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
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

func (r *commercialRepo) GetCommercials(ctx context.Context, req *entity.GetCommercialsReq) (entity.GetCommercialsRes, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.CommercialItem
	}

	var (
		res  entity.GetCommercialsRes
		data []dao
		args = make([]interface{}, 0)
	)
	res.Items = make([]entity.CommercialItem, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.name,
			ci.name AS city,
			st.name AS province,
			cs.name AS service_name,
			cs.is_accepted,
			c.created_at
		FROM
			commercials c
		JOIN cities ci ON c.city_id = ci.id
		JOIN states st ON ci.state_id = st.id
		JOIN commercial_services cs ON c.service_id = cs.id
		WHERE
			c.deleted_at IS NULL
	`

	if req.Name != "" {
		query += ` AND c.name ILIKE ?`
		args = append(args, "%"+req.Name+"%")
	}

	if req.ServiceId != "" {
		query += ` AND c.service_id = ?`
		args = append(args, req.ServiceId)
	}

	sortByMap := map[string]string{
		"name":       "c.name",
		"created_at": "c.created_at",
	}

	sortTypeMap := map[string]string{
		"asc":  "ASC",
		"desc": "DESC",
	}

	query += ` ORDER BY ` + sortByMap[req.SortBy] + ` ` + sortTypeMap[req.SortType]

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetCommercials - Failed to query")
		return res, err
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

func (r *commercialRepo) GetCommercial(ctx context.Context, req *entity.GetCommercialReq) (entity.GetCommercialRes, error) {
	var res entity.GetCommercialRes

	query := `
		SELECT
			c.name,
			c.address,
			ci.name AS city,
			st.name AS province,
			c.phone_number,
			c.business_license,
			c.image_url,
			c.latitude,
			c.longitude,
			c.about,
			cs.id AS service_id,
			cs.name AS service_name,
			cs.is_accepted,
			c.created_at
		FROM
			commercials c
		JOIN cities ci ON c.city_id = ci.id
		JOIN states st ON ci.state_id = st.id
		JOIN commercial_services cs ON c.service_id = cs.id
		JOIN commercial_listings cl ON c.id = cl.commercial_id
		WHERE
			c.deleted_at IS NULL
			AND c.id = ?
	`

	err := r.db.GetContext(ctx, &res, r.db.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetCommercial - Failed to query")
		return res, err
	}

	return res, nil
}
