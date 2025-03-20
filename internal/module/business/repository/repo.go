package repository

import (
	integMixBread "codebase-app/internal/integration/mixbread"

	"codebase-app/internal/adapter"
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
)

var _ ports.BusinessRepository = &businessRepo{}

type businessRepo struct {
	db               *sqlx.DB
	emailPublisher   jetstream.Publisher
	listingPublisher jetstream.Publisher
	mixBread         integMixBread.ServiceMixBread
}

func NewBusinessRepository(
	mixBread integMixBread.ServiceMixBread,
) *businessRepo {
	return &businessRepo{
		db:               adapter.Adapters.CrownersPostgres,
		emailPublisher:   adapter.Adapters.EmailPublisher,
		listingPublisher: adapter.Adapters.ListingModerationPublisher,
		mixBread:         mixBread,
	}
}

func (r *businessRepo) GetCredits(ctx context.Context, UserId string) (*decimal.Decimal, error) {
	var credits decimal.Decimal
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

func (r businessRepo) IsBusinessVerified(ctx context.Context, userId string) (entity.VerificationStatus, error) {
	type createable struct {
		IsPersonal              bool `db:"is_personal"`
		IsBusinessPhoneVerified bool `db:"is_business_phone_verified"`
		IsBusinessAccepted      bool `db:"is_business_accepted"`
	}

	var result entity.VerificationStatus
	result.IsVerified = true

	query := `
		SELECT
			CASE
				WHEN b.license_url IS NOT NULL THEN FALSE
				ELSE TRUE
			END AS is_personal,
			CASE
				WHEN b.phone_number_verified_at IS NOT NULL THEN TRUE
				ELSE FALSE
			END AS is_business_phone_verified,
			CASE
				WHEN b.acceptance_status = 'approved' THEN TRUE
				ELSE FALSE
			END AS is_business_accepted
		FROM
			businesses b
		WHERE
			b.user_id = ?
			AND b.deleted_at IS NULL
	`

	var c createable

	err := r.db.GetContext(ctx, &c, r.db.Rebind(query), userId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", userId).Msg("repo::IsCreateableListing - user not found")
			return result, errmsg.NewHttpErrors(404).Message("User not found or you are not a business")
		}
		log.Error().Err(err).Any("payload", userId).Msg("repo::IsCreateableListing - failed to query")
		return result, err
	}

	if c.IsPersonal && !c.IsBusinessPhoneVerified {
		log.Warn().Any("payload", userId).Msg("repo::IsCreateableListing - phone not verified")
		result.Msg = "Please verify your Canadian phone number"
		result.IsVerified = false
		return result, nil
	}

	if !c.IsBusinessAccepted {
		log.Warn().Any("payload", userId).Msg("repo::IsCreateableListing - business not accepted")
		result.Msg = "Your company need to be approved before creating a listing"
		result.IsVerified = false
		return result, nil
	}

	return result, nil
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
