package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/pgvector/pgvector-go"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) ClickAnalytics(ctx context.Context, req *entity.ClickAnalyticsReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to begin transaction")
		return err
	}
	defer tx.Rollback()

	// if both user_id and tracking_id are provided, remove tracking_id
	// because user_id has higher priority
	if req.UserId != nil && req.TrackingId != nil {
		req.TrackingId = nil
	}

	if req.UserId == nil && req.TrackingId == nil {
		log.Info().Any("payload", req).Msg("repo::ClickAnalytics - user_id and tracking_id are empty")
		return nil
	}

	// check if the listing already exists
	exists, err := r.isclickAnalyticLogExists(ctx, tx, req)
	if err != nil {
		return err
	}

	if exists {
		log.Info().Any("payload", req).Msg("repo::ClickAnalytics - click analytic log already exists")
		return nil
	}

	// increment click count
	err = r.incrementListingClick(ctx, tx, req)
	if err != nil {
		return err
	}

	// insert click analytic log
	err = r.insertClickAnalyticLog(ctx, tx, req)
	if err != nil {
		return err
	}

	// recalculate business preference
	err = r.recalculateBusinessPreference(ctx, tx, req)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to commit transaction")
		return err
	}

	return nil
}

func (r *businessRepo) incrementListingClick(ctx context.Context, tx *sqlx.Tx, req *entity.ClickAnalyticsReq) error {
	// add click count to listing
	query := `SELECT 1 FROM business_listings WHERE id = ? FOR UPDATE`
	_, err := tx.ExecContext(ctx, tx.Rebind(query), req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to query")
		return err
	}

	query = `
		UPDATE business_listings
		SET
			click_counter = click_counter + 1
		WHERE
			id = ? AND deleted_at IS NULL
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query), req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to query")
		return err
	}

	return nil
}

func (r *businessRepo) isclickAnalyticLogExists(ctx context.Context, tx *sqlx.Tx, req *entity.ClickAnalyticsReq) (bool, error) {
	var exists bool

	if req.UserId != nil {
		// check if the listing already exists
		queryCheck := `
			SELECT EXISTS (
				SELECT 1
				FROM business_history_logs
				WHERE
				listing_id = ?
				AND business_id = (SELECT id FROM businesses WHERE user_id = ?)
				AND action = 'click'
				FOR UPDATE
			)
		`
		err := tx.GetContext(ctx, &exists, r.db.Rebind(queryCheck), req.ListingId, *req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to query")
			return exists, err
		}

	}

	if req.TrackingId != nil {
		// check if the listing already exists
		queryCheck := `
			SELECT EXISTS (
				SELECT 1 FROM business_history_logs
				WHERE listing_id = ?
				AND tracking_id = ?
				AND action = 'click'
				FOR UPDATE
			)
		`
		err := tx.GetContext(ctx, &exists, r.db.Rebind(queryCheck), req.ListingId, *req.TrackingId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to query")
			return exists, err
		}
	}

	return exists, nil
}

func (r *businessRepo) insertClickAnalyticLog(ctx context.Context, tx *sqlx.Tx, req *entity.ClickAnalyticsReq) error {
	query := `
		INSERT INTO business_history_logs (
			id,
			listing_id,
			action,
			weight,
			business_id,
			tracking_id
		) VALUES (
			?,
			?,
			'click',
			0.5
	`
	args := []any{ulid.Make().String(), req.ListingId}

	if req.UserId != nil {
		query += ", (SELECT id FROM businesses WHERE user_id = ?)"
		args = append(args, *req.UserId)
	} else {
		query += ", NULL"
	}

	if req.TrackingId != nil {
		query += ", ?"
		args = append(args, *req.TrackingId)
	} else {
		query += ", NULL"
	}

	query += ")"

	_, err := tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to query")
		return err
	}

	return nil
}

func (r *businessRepo) recalculateBusinessPreference(ctx context.Context, tx *sqlx.Tx, req *entity.ClickAnalyticsReq) error {
	// recalculate business preference if user_id is provided
	if req.UserId == nil {
		return nil
	}

	// lock the business preference row
	var businessEmbedding pgvector.Vector
	query := `
			SELECT embedding FROM business_preferences WHERE business_id = (SELECT id FROM businesses WHERE user_id = ?) FOR UPDATE
		`
	err := tx.GetContext(ctx, &businessEmbedding, tx.Rebind(query), *req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to query")
		return err
	}

	var listingEmbedding *pgvector.Vector
	query = `
			SELECT embedding FROM business_listings WHERE id = ?
		`
	err = tx.GetContext(ctx, &listingEmbedding, tx.Rebind(query), req.ListingId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to query")
		return err
	}

	// if listing embedding is empty, create one
	if listingEmbedding == nil {
		type listing struct {
			Title string `db:"title"`
			Desc  string `db:"description"`
		}
		var l listing
		query := `SELECT title, description FROM business_listings WHERE id = ?`
		if err := tx.GetContext(ctx, &l, tx.Rebind(query), req.ListingId); err != nil {
			log.Error().Err(err).Any("payload", req).Msg("failed to fetch listing title and description")
			return err
		}

		embedding, err := r.mixBread.CreateEmbeddedData(ctx, l.Title+" "+l.Desc)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("failed to create embedded data")
			return err
		}

		queryUpdate := `UPDATE business_listings SET embedding = ? WHERE id = ?`
		_, err = tx.ExecContext(ctx, tx.Rebind(queryUpdate), embedding, req.ListingId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("failed to update listing embedding")
			return err
		}

		queryListing := `SELECT embedding FROM business_listings WHERE id = ?`
		if err := tx.GetContext(ctx, &listingEmbedding, tx.Rebind(queryListing), req.ListingId); err != nil {
			log.Error().Err(err).Any("payload", req).Msg("failed to fetch listing embedding")
			return err
		}
	}

	// if listing embedding is not empty, calculate new vector
	if listingEmbedding != nil {
		newBusinessVector, err := pkg.CalculateNewVector(businessEmbedding.Slice(), listingEmbedding.Slice(), 0.5)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to calculate new vector")
			return err
		}

		query = `
			UPDATE business_preferences SET embedding = ? WHERE business_id = (SELECT id FROM businesses WHERE user_id = ?)
		`
		_, err = tx.ExecContext(ctx, tx.Rebind(query),
			pgvector.NewVector(newBusinessVector),
			*req.UserId,
		)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to query")
			return err
		}
	}

	return nil
}
