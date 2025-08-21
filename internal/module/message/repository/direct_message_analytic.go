package repository

import (
	"codebase-app/internal/module/message/entity"
	"codebase-app/pkg"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/pgvector/pgvector-go"
	"github.com/rs/zerolog/log"
)

func (r *msgRepository) MessageAnalytics(ctx context.Context, req *entity.MessageAnalyticsReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("failed to begin transaction")
		return err
	}
	defer tx.Rollback()

	exists, err := r.messageExists(ctx, tx, req)
	if err != nil {
		return err
	}

	if exists {
		log.Info().Any("payload", req).Msg("message already exists")
		return nil
	}

	if err := r.insertMessageLog(ctx, tx, req); err != nil {
		return err
	}

	if err := r.incrementMessageCounter(ctx, tx, req.ListingId); err != nil {
		return err
	}

	if err := r.updateBusinessPreferences(ctx, tx, req); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("failed to commit transaction")
		return err
	}

	return nil
}

func (r *msgRepository) messageExists(ctx context.Context, tx *sqlx.Tx, req *entity.MessageAnalyticsReq) (bool, error) {
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT 1 FROM business_history_logs
			WHERE listing_id = ?
			AND business_id = (SELECT id FROM businesses WHERE user_id = ?)
			AND action = 'message'
			FOR UPDATE
		)`
	err := tx.GetContext(ctx, &exists, tx.Rebind(query), req.ListingId, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("failed to check message existence")
		return false, err
	}
	return exists, nil
}

func (r *msgRepository) insertMessageLog(ctx context.Context, tx *sqlx.Tx, req *entity.MessageAnalyticsReq) error {
	query := `
		INSERT INTO business_history_logs (id, listing_id, action, weight, business_id)
		VALUES (?, ?, 'message', 1.0, (SELECT id FROM businesses WHERE user_id = ?))
	`
	_, err := tx.ExecContext(ctx, tx.Rebind(query), ulid.Make().String(), req.ListingId, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("failed to insert message log")
	}
	return err
}

func (r *msgRepository) incrementMessageCounter(ctx context.Context, tx *sqlx.Tx, listingId string) error {
	queryLock := `SELECT 1 FROM business_listings WHERE id = ? FOR UPDATE`
	if _, err := tx.ExecContext(ctx, tx.Rebind(queryLock), listingId); err != nil {
		log.Error().Err(err).Any("listing_id", listingId).Msg("failed to lock listing")
		return err
	}

	queryUpdate := `UPDATE business_listings SET message_counter = message_counter + 1 WHERE id = ? AND deleted_at IS NULL`
	_, err := tx.ExecContext(ctx, tx.Rebind(queryUpdate), listingId)
	if err != nil {
		log.Error().Err(err).Any("listing_id", listingId).Msg("failed to update message counter")
	}
	return err
}

func (r *msgRepository) updateBusinessPreferences(ctx context.Context, tx *sqlx.Tx, req *entity.MessageAnalyticsReq) error {
	var (
		businessEmbedding pgvector.Vector
		listingEmbedding  *pgvector.Vector
	)

	queryBusiness := `
		SELECT embedding FROM business_preferences
		WHERE business_id = (SELECT id FROM businesses WHERE user_id = ?) FOR UPDATE`
	if err := tx.GetContext(ctx, &businessEmbedding, tx.Rebind(queryBusiness), req.UserId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("failed to fetch business embedding")
		return err
	}

	queryListing := `SELECT embedding FROM business_listings WHERE id = ?`
	if err := tx.GetContext(ctx, &listingEmbedding, tx.Rebind(queryListing), req.ListingId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("failed to fetch listing embedding")
		return err
	}

	// if business listing embedding is empty, then request mixbread to calculate new vector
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

		queryListing = `SELECT embedding FROM business_listings WHERE id = ?`
		if err := tx.GetContext(ctx, &listingEmbedding, tx.Rebind(queryListing), req.ListingId); err != nil {
			log.Error().Err(err).Any("payload", req).Msg("failed to fetch listing embedding")
			return err
		}
	}

	if listingEmbedding != nil {
		newBusinessVector, err := pkg.CalculateNewVector(businessEmbedding.Slice(), listingEmbedding.Slice(), 1.0)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("failed to calculate new vector")
			return err
		}

		queryUpdate := `
			UPDATE business_preferences
			SET embedding = ?
			WHERE business_id = (SELECT id FROM businesses WHERE user_id = ?)`
		_, err = tx.ExecContext(ctx, tx.Rebind(queryUpdate), pgvector.NewVector(newBusinessVector), req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("failed to update business preferences")
			return err
		}
	}

	return nil

}
