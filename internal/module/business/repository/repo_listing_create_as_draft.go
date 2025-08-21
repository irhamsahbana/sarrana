package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/lib/pq"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) CreateListingAsDraft(ctx context.Context, req *entity.CreateListingReq) (entity.DirectPublishResult, error) {
	var (
		res       entity.DirectPublishResult
		listingId = ulid.Make().String()
	)

	res.ListingId = listingId
	res.Duration = req.Duration

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Any("payload", req.Log()).Msg("repo::CreateListingAsDraft - failed to begin transaction")
		return res, err
	}
	defer tx.Rollback()

	// create service if not exist
	if req.ServiceOther != nil {
		serviceId := ulid.Make().String()
		req.ServiceId = &serviceId

		query := `INSERT INTO business_services (id, name) VALUES (?, ?)`
		_, err = tx.ExecContext(ctx, tx.Rebind(query), serviceId, *req.ServiceOther)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert service")
			return res, err
		}
	}

	// insert listing
	query := `
		INSERT INTO business_listings (
			id,
			business_id,
			service_id,
			city_id,
			title,
			price,
			payment_type,
			description,
			latitude,
			longitude,
			image_url,
			image_filename,
			hashtags,
			color_hexadecimal,
			embedding
		) VALUES (?, (SELECT id FROM businesses WHERE user_id = ?),
			?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
		)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query),
		listingId,
		req.UserId,
		req.ServiceId,
		req.CityId,
		req.Title,
		req.Price,
		req.PaymentType,
		req.Description,
		req.Latitude,
		req.Longitude,
		req.ImgURL,
		req.ImgFilename,
		pq.Array(req.Hashtags),
		req.ColorHex,
		req.EmbeddedData,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req.Log()).Msg("repo::CreateListingAsDraft - failed to insert listing")
		return res, err
	}

	if len(req.Boosters) > 0 {
		err := r.createBoosters(ctx, tx, listingId, req.Boosters)
		if err != nil {
			log.Error().Err(err).Any("payload", req.Log()).Msg("repo::CreateListing - Failed to insert boosters")
			return res, err
		}
	}

	type plan struct {
		Name  string  `db:"name"`
		Price float64 `db:"price"`
	}
	var (
		p plan
	)

	query = `SELECT name, price FROM business_plans WHERE duration = ?`
	err = tx.GetContext(ctx, &p, r.db.Rebind(query), req.Duration)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Int64("duration", req.Duration).Msg("repo::CreateListing - Duration not found")
			return res, errmsg.NewHttpErrors(404).Message("Duration not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to query plan name")
	}

	if err = tx.Commit(); err != nil {
		log.Error().Any("payload", req.Log()).Msg("repo::CreateListingAsDraft - failed to commit transaction")
		return res, err
	}

	return res, nil
}
