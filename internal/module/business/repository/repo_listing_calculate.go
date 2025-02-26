package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/fee"
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
)

type clplan struct {
	Name     string          `db:"name"`
	Duration int64           `db:"duration"`
	Credits  decimal.Decimal `db:"credits"`
	Price    float64         `db:"price"`
}
type clbooster struct {
	Name    string          `db:"name"`
	Price   decimal.Decimal `db:"price"`
	Credits decimal.Decimal `db:"credits"`
}

func (r businessRepo) CalculateListing(ctx context.Context, req *entity.CalculateListingReq) (entity.CalculateListingResp, error) {
	var res entity.CalculateListingResp
	res.Items = make([]entity.ItemCalculation, 0, 3)

	// Query the plan details based on duration
	plan, err := r.getPlanByDuration(ctx, req.Duration)
	if err != nil {
		return res, err
	}

	// Query the boosters if provided
	boosters, err := r.getBoostersByCodes(ctx, req.Boosters)
	if err != nil {
		return res, err
	}

	res.Items = append(res.Items, entity.ItemCalculation{
		Name:    plan.Name,
		Price:   decimal.NewFromFloat(plan.Price),
		Credits: plan.Credits,
	})

	for _, b := range boosters {
		res.Items = append(res.Items, entity.ItemCalculation{
			Name:    b.Name,
			Price:   b.Price,
			Credits: b.Credits,
		})
	}

	// Query Tax percentage base on city
	percentage, err := r.getTaxPercentage(ctx, req.UserId)
	if err != nil {
		return res, err
	}
	res.TaxPerCentage = &percentage

	err = r.processCreditsMethod(ctx, req, &res, plan, boosters)
	if err != nil {
		return res, err
	}

	err = r.processDirectMethod(&res, plan, boosters)
	if err != nil {
		return res, err
	}

	return res, nil
}

func (r businessRepo) getPlanByDuration(ctx context.Context, duration int64) (clplan, error) {
	var p clplan
	query := `
		SELECT
			bp.name,
			bp.duration,
			bp.credits,
			bp.price
		FROM
			business_plans bp
		WHERE
			bp.duration = ?
			AND bp.duration IS NOT NULL
	`
	if err := r.db.GetContext(ctx, &p, r.db.Rebind(query), duration); err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Msg("Plan not found")
			return p, errmsg.NewHttpErrors(404).Message("Duration not found")
		}
		log.Error().Err(err).Msg("Failed to query plan by duration")
		return p, err
	}
	return p, nil
}

func (r businessRepo) getBoostersByCodes(ctx context.Context, codes []string) ([]clbooster, error) {
	var boosters []clbooster
	if len(codes) == 0 {
		return boosters, nil
	}

	query := `
		SELECT
			b.name,
			b.price,
			b.credits
		FROM
			business_boosters b
		WHERE
			b.code IN (?)
	`

	query, args, err := sqlx.In(query, codes)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create IN query for boosters")
		return boosters, err
	}

	if err := r.db.SelectContext(ctx, &boosters, r.db.Rebind(query), args...); err != nil {
		log.Error().Err(err).Msg("Failed to query boosters")
		return boosters, err
	}
	return boosters, nil
}

func (r businessRepo) getTaxPercentage(
	ctx context.Context,
	userId string,
) (decimal.Decimal, error) {
	query := `
		SELECT
			s.name
		FROM
			businesses b
		JOIN
			cities c ON c.id = b.city_id
		JOIN
			states s ON s.id = c.state_id
		WHERE
			b.user_id = ?
			AND b.deleted_at IS NULL
	`
	var percentage decimal.Decimal
	var stateName string
	if err := r.db.GetContext(ctx, &stateName, r.db.Rebind(query), userId); err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Msg("City not found")
			return percentage, errmsg.NewHttpErrors(404).Message("City not found")
		}
		log.Error().Err(err).Msg("Failed to query city")
		return percentage, err
	}

	percentage = decimal.NewFromFloat(0.05) // 5%
	if stateName == "New Brunswick" {
		percentage = decimal.NewFromFloat(0.15) // 15%
	} else if stateName == "Ontario" {
		percentage = decimal.NewFromFloat(0.13) // 13%
	}

	return percentage, nil
}

func (r businessRepo) processCreditsMethod(
	ctx context.Context,
	req *entity.CalculateListingReq,
	res *entity.CalculateListingResp,
	p clplan,
	boosters []clbooster) error {
	query := `
		SELECT
			b.credits
		FROM
			businesses b
		WHERE
			b.user_id = ?
			AND b.deleted_at IS NULL
	`

	var credits decimal.Decimal
	if err := r.db.GetContext(ctx, &credits, r.db.Rebind(query), req.UserId); err != nil {
		log.Error().Err(err).Msg("Failed to query user credits")
		return err
	}

	creditsNeeded := p.Credits
	for _, b := range boosters {
		creditsNeeded = creditsNeeded.Add(b.Credits)
	}

	isSufficient := credits.GreaterThanOrEqual(creditsNeeded)
	shortfall := decimal.Zero
	if !isSufficient {
		shortfall = creditsNeeded.Sub(credits)
	}

	res.CreditBalance = &credits
	res.TotalCredits = &creditsNeeded
	res.Shortfall = &shortfall
	res.IsSufficient = &isSufficient

	return nil
}

func (r businessRepo) processDirectMethod(
	res *entity.CalculateListingResp,
	p clplan,
	boosters []clbooster) error {

	totalPrice := decimal.NewFromFloat(p.Price)
	for _, b := range boosters {
		totalPrice = totalPrice.Add(b.Price)
	}

	// totalPayment = totalPrice + tax with round up to 2 decimal
	totalPayment, _ := fee.CalculatePrice(totalPrice, *res.TaxPerCentage, decimal.Zero, true)
	totalPayment = totalPayment.RoundCeil(2)

	// taxAmount = totalPayment - totalPrice with round up to 2 decimal
	taxAmount := totalPayment.Sub(totalPrice).RoundCeil(2)

	taxPercentage := *res.TaxPerCentage
	taxPercentage = taxPercentage.Mul(decimal.NewFromFloat(100))

	res.TaxPerCentage = &taxPercentage
	res.TotalPrice = &totalPrice
	res.TaxAmount = &taxAmount
	res.TotalPayment = &totalPayment

	return nil
}
