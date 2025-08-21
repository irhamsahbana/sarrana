package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

type status struct {
	AccStatus string  `db:"acceptance_status"`
	ExpStatus *string `db:"expiration_status"`
}

func (r *businessRepo) UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error {
	// Begin database transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				log.Error().Err(rollbackErr).Any("payload", req).Msg("repo::UpdateListing - Failed to rollback transaction")
			}
		} else {
			if commitErr := tx.Commit(); commitErr != nil {
				log.Error().Err(commitErr).Any("payload", req).Msg("repo::UpdateListing - Failed to commit transaction")
			}
		}
	}()

	if req.ServiceOther != nil {
		serviceId := ulid.Make().String()
		req.ServiceId = &serviceId

		query := `INSERT INTO business_services (id, name) VALUES (?, ?)`
		_, err = tx.ExecContext(ctx, tx.Rebind(query), serviceId, *req.ServiceOther)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateListing - Failed to insert service")
			return err
		}
	}

	// Lock the listing row for update
	status, err := lockListingRow(tx, ctx, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to lock listing row")
		return err
	}

	isHaveColorOrPremiumBooster := false
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM business_listing_boosters lb
			JOIN business_boosters b ON lb.booster_id = b.id
			WHERE lb.listing_id = ?
			AND (
				b.code = 'color' OR
				b.code = 'premium'
			)
		) AS is_have_color_or_premium_booster
	`
	err = tx.GetContext(ctx, &isHaveColorOrPremiumBooster, tx.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateListing - Failed to check color booster")
		return err
	}

	// Validate acceptance status
	if status.AccStatus == "awaiting_approval" || status.AccStatus == "rejected" {
		log.Warn().Any("payload", req).Msg("Listing is not published yet or rejected")
		return errmsg.NewHttpErrors(403).Message("Listing is not published yet or rejected")
	}

	// Construct update query based on IsSafeGuardError
	query, args := buildUpdateListingQuery(req, status, isHaveColorOrPremiumBooster)

	// Execute the update query
	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("Failed to update listing")
	}

	return err
}

// lockListingRow locks the listing row for update and returns its status
func lockListingRow(tx *sqlx.Tx, ctx context.Context, id string) (status, error) {
	var stat status
	query := `
		SELECT
			l.acceptance_status,
			CASE
				WHEN l.end_date IS NULL THEN NULL
				WHEN l.end_date < NOW() THEN 'expired'
				ELSE 'active'
			END AS expiration_status
		FROM business_listings l
		WHERE id = ? FOR UPDATE`
	err := tx.GetContext(ctx, &stat, tx.Rebind(query), id)
	return stat, err
}

// buildUpdateListingQuery constructs the SQL update query and arguments
func buildUpdateListingQuery(req *entity.UpdateListingReq, stat status, isHaveColorOrPremiumBooster bool) (string, []any) {
	var query string
	args := []any{
		req.Title, req.Price, req.PaymentType, pq.Array(req.Hashtags),
		req.Desc, req.ServiceId, req.CityId, req.Lat, req.Lon,
	}

	// Set acceptance status based on the current status and expiration status
	if req.IsSafeGuardError {
		query = `
			UPDATE business_listings
			SET
				title = ?,
				price = ?,
				payment_type = ?,
				hashtags = ?,
				description = ?,
				service_id = ?,
				city_id = ?,
				latitude = ?,
				longitude = ?,
				is_edited = TRUE,
		`
		query += constructAcceptanceStatusClause(stat)
	} else {
		query = `
			UPDATE business_listings
			SET
				title = ?,
				price = ?,
				payment_type = ?,
				hashtags = ?,
				description = ?,
				service_id = ?,
				city_id = ?,
				latitude = ?,
				longitude = ?,
				is_edited = FALSE,
		`
		query += constructAcceptanceStatusClause(stat)
	}

	// Add image fields if provided
	if req.Img != "" {
		query += `
			image_url = ?,
			image_filename = ?,
		`
		args = append(args, req.Img, req.ImgFilename)
	}

	// change color of the listing if the user has color booster or premium booster
	if isHaveColorOrPremiumBooster && req.ColorHex != nil {
		query += `
			color_hexadecimal = ?,
		`
		args = append(args, req.ColorHex)
	}

	// Add final clause and arguments
	query += `
			updated_at = NOW(),
			embedding = ?
		WHERE
			id = ?
			AND deleted_at IS NULL
	`
	args = append(args, req.EmbeddedData, req.Id)
	return query, args
}

// constructAcceptanceStatusClause constructs the acceptance_status update clause
func constructAcceptanceStatusClause(stat status) string {
	switch {
	case stat.AccStatus == "published" && stat.ExpStatus != nil && *stat.ExpStatus == "active":
		return `acceptance_status = 'published',`
	case stat.AccStatus == "published" && stat.ExpStatus != nil && *stat.ExpStatus == "expired":
		return `
			acceptance_status = 'created',
			duration = NULL,
			start_date = NULL,
			end_date = NULL,
		`
	case stat.AccStatus == "created":
		return `acceptance_status = 'created',`
	default:
		return ""
	}
}
