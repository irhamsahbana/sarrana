package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"context"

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
	)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			cl.id,
			cl.title,
			ci.name AS city,
			st.name AS province,
			cl.acceptance_status,
			cl.image_url,
			cl.created_at
			-- TO_CHAR(cl.created_at, 'YYYY-MM-DD HH24:MI:SS') AS created_at
		FROM
			commercial_listings cl
		JOIN
			cities ci ON cl.city_id = ci.id
		JOIN
			states st ON ci.state_id = st.id
	`

	query += `
		LIMIT ? OFFSET ?
	`

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), req.Paginate, (req.Page-1)*req.Paginate)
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
