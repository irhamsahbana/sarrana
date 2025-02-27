package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
)

func (r *businessRepo) BuyPlan(ctx context.Context, req *entity.BuyPlanReq) (entity.BuyPlanResult, error) {
	type plan struct {
		Id      string          `db:"id"`
		Name    string          `db:"name"`
		Price   decimal.Decimal `db:"price"`
		Credits decimal.Decimal `db:"credits"`
	}

	var (
		res                entity.BuyPlanResult
		p                  plan
		commecialPaymentId = ulid.Make().String()
		planQty            = decimal.NewFromInt(req.Qty)
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to begin transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			if errRB := tx.Rollback(); errRB != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to rollback transaction")
			}
			return
		}

		if errCommit := tx.Commit(); errCommit != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to commit transaction")
			return
		}
	}()

	query := `
		SELECT
			name,
			price,
			credits
		FROM
			business_plans
		WHERE
			id = ?
	`

	err = tx.GetContext(ctx, &p, tx.Rebind(query), req.PlanId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::BuyPlan - Plan not found")
			err = errmsg.NewHttpErrors(404, errmsg.WithMessage("Plan not found"))
			return res, err
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to query")
		return res, err
	}

	if p.Name != "Custom Plan" && req.Qty > 1 {
		log.Error().Any("payload", req).Msg("repo::BuyPlan - Invalid quantity")
		return res, errmsg.NewHttpErrors(400).Add("qty", "only 1 quantity is allowed for this plan")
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

	// get tax percentage
	taxPercent, err := r.getTaxPercentage(ctx, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to get tax percentage")
		return res, err
	}

	var (
		planAmount    = p.Price.Mul(planQty)
		planTaxAmount = planAmount.Mul(taxPercent)
		totalAmount   = planAmount.Add(planTaxAmount).RoundCeil(2)
	)

	query = `
		INSERT INTO payments (id, user_id, amount, credits)
		VALUES (?, ?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query),
		commecialPaymentId,
		req.UserId,
		totalAmount,
		p.Credits.Mul(decimal.NewFromInt(req.Qty)),
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to insert")
		return res, err
	}

	query = `
		INSERT INTO payment_items (
			id,
			payment_id,
			name,
			qty,
			per_item_amount,
			total_amount
		) VALUES
			(?, ?, ?, ?, ?, ?),
			(?, ?, ?, ?, ?, ?)
	`

	bpt := entity.BuyPlanTax{
		Name:  "Tax " + taxPercent.Mul(decimal.NewFromFloat(100)).String() + "%",
		Qty:   1,
		Total: planAmount.Mul(taxPercent),
	}

	_, err = tx.ExecContext(ctx, tx.Rebind(query),
		ulid.Make().String(), commecialPaymentId, p.Name, req.Qty, p.Price, planAmount,
		ulid.Make().String(), commecialPaymentId, bpt.Name, bpt.Qty, bpt.Total, bpt.Total,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::BuyPlan - Failed to insert")
		return res, err
	}

	res.Price = p.Price
	res.Tax = &bpt

	return res, nil
}
