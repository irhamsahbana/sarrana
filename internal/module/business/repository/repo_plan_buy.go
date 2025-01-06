package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) BuyPlan(ctx context.Context, req *entity.BuyPlanReq) (entity.BuyPlanResult, error) {
	type plan struct {
		Id    string  `db:"id"`
		Name  string  `db:"name"`
		Price float64 `db:"price"`
	}

	var (
		res                entity.BuyPlanResult
		p                  plan
		commecialPaymentId = ulid.Make().String()
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to begin transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to rollback transaction")
			}
			return
		}

		err = tx.Commit()
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to commit transaction")
			return
		}
	}()

	query := `
		SELECT
			name,
			price
		FROM
			business_plans
		WHERE
			id = ?
	`

	err = tx.GetContext(ctx, &p, tx.Rebind(query), req.PlanId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to query")
		return res, err
	}

	if p.Name != "Custom Plan" && req.Qty > 1 {
		log.Error().Any("payload", req).Msg("repo::BuyPlan - Invalid quantity")
		return res, errmsg.NewHttpErrors(400).Add("qty", "only 1 quantity is allowed for this plan.")
	}

	query = `SELECT email FROM users WHERE id = ?`
	err = tx.GetContext(ctx, &res.UserEmail, tx.Rebind(query), req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to query")
		return res, err
	}

	res.PaymentId = commecialPaymentId
	res.PlanId = req.PlanId
	res.Name = p.Name
	res.Price = p.Price

	query = `
		INSERT INTO business_payments (id, user_id, amount)
		VALUES (?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query), commecialPaymentId, req.UserId, p.Price*float64(req.Qty))
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to insert")
		return res, err
	}

	query = `
		INSERT INTO business_payment_items (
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
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to insert")
		return res, err
	}

	return res, nil
}
