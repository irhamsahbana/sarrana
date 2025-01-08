package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *businessRepo) RateBusiness(ctx context.Context, req *entity.RateBusinessReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RateBusiness - failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			errRB := tx.Rollback()
			if errRB != nil {
				log.Error().Err(errRB).Any("payload", req).Msg("repo::RateBusiness - failed to rollback transaction")
			}
			return
		}
		errCommit := tx.Commit()
		if errCommit != nil {
			log.Error().Err(errCommit).Any("payload", req).Msg("repo::RateBusiness - failed to commit transaction")
		}
	}()

	queryOwner := `SELECT user_id FROM businesses WHERE id = ? FOR UPDATE`
	var ownerId string
	err = tx.GetContext(ctx, &ownerId, tx.Rebind(queryOwner), req.BusinessId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::RateBusiness - business not found")
			return errmsg.NewHttpErrors(404).Message("Business not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::RateBusiness - failed to get business owner")
		return err
	}

	if ownerId == req.UserId {
		log.Warn().Any("payload", req).Msg("repo::RateBusiness - user cannot rate their own business")
		return errmsg.NewHttpErrors(403).Message("You cannot rate your own business")
	}

	query := `
		INSERT INTO business_ratings
			(user_id, business_id, rating)
		VALUES
			(?, ?, ?)
		ON CONFLICT (user_id, business_id) DO UPDATE
		SET
			rating = EXCLUDED.rating
	`
	_, err = tx.ExecContext(ctx, tx.Rebind(query), req.UserId, req.BusinessId, req.Rate)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RateBusiness - failed to rate business")
		return err
	}

	query = `
		UPDATE businesses b
		SET
			rating = COALESCE(sub.avg_rating, 0),
			total_reviews = COALESCE(sub.total_reviews, 0),
			updated_at = NOW()
		FROM (
			SELECT
				AVG(rating) AS avg_rating,
				COUNT(*) AS total_reviews
			FROM business_ratings
			WHERE business_id = ?
		) sub
		WHERE b.id = ?
	`
	_, err = tx.ExecContext(ctx, tx.Rebind(query), req.BusinessId, req.BusinessId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RateBusiness - failed to update business rating")
		return err
	}

	return nil
}
