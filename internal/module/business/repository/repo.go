package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/business/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
)

var _ ports.BusinessRepository = &businessRepo{}

type businessRepo struct {
	db             *sqlx.DB
	emailPublisher jetstream.Publisher
}

func NewBusinessRepository() *businessRepo {
	return &businessRepo{
		db:             adapter.Adapters.CrownersPostgres,
		emailPublisher: adapter.Adapters.EmailPublisher,
	}
}

func (r *businessRepo) GetCredits(ctx context.Context, UserId string) (*int64, error) {
	var credits int64
	query := `SELECT credits FROM businesses WHERE user_id = ?`
	err := r.db.GetContext(ctx, &credits, r.db.Rebind(query), UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", UserId).Msg("repo::GetCredits - failed to query")
		return nil, err
	}

	return &credits, nil
}

func (r *businessRepo) IsDurationExist(ctx context.Context, duration int64) error {
	var exist bool
	query := `SELECT EXISTS(SELECT 1 FROM business_plans WHERE duration = ?)`
	err := r.db.GetContext(ctx, &exist, r.db.Rebind(query), duration)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Int64("duration", duration).Msg("repo::IsDurationExist - duration not found")
			return errmsg.NewHttpErrors(404).Message("Duration not found")
		}
		log.Error().Err(err).Int64("duration", duration).Msg("repo::IsDurationExist - failed to query")
		return errmsg.NewHttpErrors(404).Message("Duration not found")
	}

	if !exist {
		log.Warn().Int64("duration", duration).Msg("repo::IsDurationExist - duration not found")
		return errmsg.NewHttpErrors(404).Message("Duration not found")
	}

	return nil
}
