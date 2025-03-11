package repository

import (
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) ClickAnalytics(ctx context.Context, req *entity.ClickAnalyticsReq) error {
	var args = make([]any, 0)
	query := `
		INSERT INTO business_history_logs (
			id,
			listing_id,
			action,
			weight,
			business_id
		) VALUES (
			?,
			?,
			'click',
			0.5
	`
	args = append(args, ulid.Make().String(), req.ListingId)

	if req.UserId != nil {
		query += ", (SELECT id FROM businesses WHERE user_id = ?)"
		args = append(args, *req.UserId)
	} else {
		query += ", NULL"
	}

	query += ")"

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::ClickAnalytics - failed to query")
		return err
	}

	return nil
}
