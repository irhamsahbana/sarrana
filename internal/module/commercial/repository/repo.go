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

func (r *commercialRepo) BuyCommercialPlan(ctx context.Context, req *entity.BuyCommercialPlanReq) (entity.BuyCommercialPlanResult, error) {
	type plan struct {
		Id    string  `db:"id"`
		Name  string  `db:"name"`
		Price float64 `db:"price"`
	}

	var (
		res                entity.BuyCommercialPlanResult
		p                  plan
		commecialPaymentId = ulid.Make().String()
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyCommercialPlan - Failed to begin transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::BuyCommercialPlan - Failed to rollback transaction")
			}
			return
		}

		err = tx.Commit()
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::BuyCommercialPlan - Failed to commit transaction")
			return
		}
	}()

	query := `
		SELECT
			name,
			price
		FROM
			commercial_plans
		WHERE
			id = ?
	`

	err = tx.GetContext(ctx, &p, tx.Rebind(query), req.PlanId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyCommercialPlan - Failed to query")
		return res, err
	}

	if p.Name != "Custom Plan" && req.Qty > 1 {
		log.Error().Any("payload", req).Msg("repo::BuyCommercialPlan - Invalid quantity")
		return res, errmsg.NewHttpErrors(400).Add("qty", "only 1 quantity is allowed for this plan.")
	}

	query = `SELECT email FROM users WHERE id = ?`
	err = tx.GetContext(ctx, &res.UserEmail, tx.Rebind(query), req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyCommercialPlan - Failed to query")
		return res, err
	}

	res.PaymentId = commecialPaymentId
	res.PlanId = req.PlanId
	res.Name = p.Name
	res.Price = p.Price

	query = `
		INSERT INTO commercial_payments (id, user_id, amount)
		VALUES (?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query), commecialPaymentId, req.UserId, p.Price*float64(req.Qty))
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyCommercialPlan - Failed to insert")
		return res, err
	}

	query = `
		INSERT INTO commercial_payment_items (
			id,
			payment_id,
			name,
			qty,
			per_item_amount,
			total_amount
		) VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query), ulid.Make().String(), commecialPaymentId, p.Name, req.Qty, p.Price, p.Price*float64(req.Qty))
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyCommercialPlan - Failed to insert")
		return res, err
	}

	return res, nil
}

func (r *commercialRepo) GetCommercialCredits(ctx context.Context, UserId string) (*int64, error) {
	var credits int64
	query := `SELECT credits FROM commercials WHERE user_id = ?`
	err := r.db.GetContext(ctx, &credits, r.db.Rebind(query), UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", UserId).Msg("repo::GetCommercialCredits - failed to query")
		return nil, err
	}

	return &credits, nil
}

func (r *commercialRepo) IsDurationExist(ctx context.Context, duration int64) error {
	var exist bool
	query := `SELECT EXISTS(SELECT 1 FROM commercial_plans WHERE duration = ?)`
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
