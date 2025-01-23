package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/fee"
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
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

func (r businessRepo) UpdateRegistryFile(ctx context.Context, req *entity.UpdateRegistryFileReq) error {
	var (
		query string
		args  = make([]any, 0, 3)
	)

	switch req.DocType {
	case "image":
		query = `
			UPDATE businesses
			SET
				image_url = ?,
				image_filename = ?
			WHERE user_id = ?
			AND deleted_at IS NULL
		`
		args = append(args, req.URL, req.Filename, req.UserId)

		queryOldFile := `SELECT image_filename FROM businesses WHERE user_id = ? AND deleted_at IS NULL`
		err := r.db.GetContext(ctx, &req.OldFilename, r.db.Rebind(queryOldFile), req.UserId)
		if err != nil && err != sql.ErrNoRows {
			req.RemoveFile()
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryFile - failed to get old filename")
		}
	case "license":
		query = `
			UPDATE businesses
			SET
				license_url = ?,
				license_filename = ?
			WHERE user_id = ?
			AND deleted_at IS NULL
		`
		args = append(args, req.URL, req.Filename, req.UserId)

		queryOldFile := `SELECT license_filename FROM businesses WHERE user_id = ? AND deleted_at IS NULL`
		err := r.db.GetContext(ctx, &req.OldFilename, r.db.Rebind(queryOldFile), req.UserId)
		if err != nil && err != sql.ErrNoRows {
			req.RemoveFile()
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryFile - failed to get old filename")
		}
	case "document":
		query = `
			UPDATE businesses
			SET
				document_url = ?,
				document_filename = ?
			WHERE user_id = ?
			AND deleted_at IS NULL
		`
		args = append(args, req.URL, req.Filename, req.UserId)

		queryOldFile := `SELECT document_filename FROM businesses WHERE user_id = ? AND deleted_at IS NULL`
		err := r.db.GetContext(ctx, &req.OldFilename, r.db.Rebind(queryOldFile), req.UserId)
		if err != nil && err != sql.ErrNoRows {
			req.RemoveFile()
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryFile - failed to get old filename")
		}
	}

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), args...)
	if err != nil {
		req.RemoveFile()
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryFile - failed to update registry file")
		return err
	}

	return nil
}

func (r businessRepo) IsBusinessCompany(ctx context.Context, userId string) (bool, error) {
	var isCompany bool
	query := `
		SELECT
			CASE
				WHEN b.license_url IS NOT NULL THEN TRUE
				ELSE FALSE
			END AS is_company
		FROM
			businesses b
		WHERE
			b.user_id = ?
			AND b.deleted_at IS NULL
	`
	err := r.db.GetContext(ctx, &isCompany, r.db.Rebind(query), userId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", userId).Msg("repo::IsBusinessCompany - user not found")
			return false, errmsg.NewHttpErrors(404).Message("User not found or you are not a business")
		}
		log.Error().Err(err).Any("payload", userId).Msg("repo::IsBusinessCompany - failed to query")
		return false, err
	}

	return isCompany, nil
}

func (r businessRepo) CalculateListing(ctx context.Context, req *entity.CalculateListingReq) (entity.CalculateListingResp, error) {
	type plan struct {
		Name     string  `db:"name"`
		Duration int64   `db:"duration"`
		Credits  int64   `db:"credits"`
		Price    float64 `db:"price"`
	}
	type booster struct {
		Name    string          `db:"name"`
		Price   decimal.Decimal `db:"price"`
		Credits decimal.Decimal `db:"credits"`
	}
	var (
		res        entity.CalculateListingResp
		p          plan
		boosters   []booster
		TotalPrice decimal.Decimal
	)
	res.Items = make([]entity.ItemCalculation, 0, 3)
	res.Method = req.Method

	queryDuration := `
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

	err := r.db.GetContext(ctx, &p, r.db.Rebind(queryDuration), req.Duration)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::CalculateListing - failed to query duration")
			return res, errmsg.NewHttpErrors(404).Message("Duration not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::CalculateListing - failed to query duration")
		return res, err
	}

	queryBoosters := `
		SELECT
			b.name,
			b.price,
			b.credits
		FROM
			business_boosters b
		WHERE
			b.code IN (?)
	`
	if len(req.Boosters) > 0 {
		query, args, err := sqlx.In(queryBoosters, req.Boosters)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::CalculateListing - failed to create in query")
			return res, err
		}

		err = r.db.SelectContext(ctx, &boosters, r.db.Rebind(query), args...)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::CalculateListing - failed to query boosters")
			return res, err
		}
	}

	if req.Method == "credits" {
		res.Items = append(res.Items, entity.ItemCalculation{
			Name: p.Name,
			Cost: decimal.NewFromInt(p.Credits),
		})

		queryCredits := `
			SELECT
				b.credits
			FROM
				businesses b
			WHERE
				b.user_id = ?
				AND b.deleted_at IS NULL
		`

		var credits decimal.Decimal
		err := r.db.GetContext(ctx, &credits, r.db.Rebind(queryCredits), req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::CalculateListing - failed to query credits")
			return res, err
		}
		creditsNeedToPay := decimal.NewFromInt(p.Credits)
		for _, b := range boosters {
			creditsNeedToPay = creditsNeedToPay.Add(b.Credits)
			res.Items = append(res.Items, entity.ItemCalculation{
				Name: b.Name,
				Cost: b.Credits,
			})
		}

		IsSufficient := credits.GreaterThanOrEqual(creditsNeedToPay)

		if !IsSufficient {
			Shortfall := creditsNeedToPay.Sub(credits)
			res.Shortfall = &Shortfall
		} else {
			shortfall := decimal.NewFromInt(0)
			res.Shortfall = &shortfall
		}

		res.TotalCredits = &credits
		res.IsSufficient = &IsSufficient
	} else if req.Method == "direct" {
		res.Items = append(res.Items, entity.ItemCalculation{
			Name: p.Name,
			Cost: decimal.NewFromFloat(p.Price),
		})

		TotalPrice = decimal.NewFromFloat(p.Price)
		TaxPercentage := decimal.NewFromFloat(0.1)

		for _, b := range boosters {
			TotalPrice = TotalPrice.Add(b.Price)
			res.Items = append(res.Items, entity.ItemCalculation{
				Name: b.Name,
				Cost: b.Price,
			})
		}

		totalPriceNeedToPay, _ := fee.CalculatePrice(TotalPrice, TaxPercentage, decimal.NewFromInt(0), true)

		res.TaxPerCentage = &TaxPercentage
		res.TotalPrice = &TotalPrice
		res.TotalPayment = &totalPriceNeedToPay
	} else {
		return res, errmsg.NewHttpErrors(400).Message("Invalid method")
	}

	return res, nil
}
