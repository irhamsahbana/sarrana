package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

type acceptListing struct {
	Id           string `db:"id"`
	CommercialId string `db:"commercial_id"`
	Status       string `db:"acceptance_status"`
	Duration     *int   `db:"duration"`
	IsPublished  bool   `db:"is_published"`
}

func (r *commercialRepo) AcceptListing(ctx context.Context, req *entity.AcceptListingReq) error {
	tx, err := r.AcceptListingBeginTransaction(ctx)
	if err != nil {
		return err
	}
	defer r.AcceptListingHandleTransaction(tx, err, req)

	err = r.AcceptListingLockListingAndCommercial(ctx, tx, req)
	if err != nil {
		return err
	}

	switch req.AcceptanceStatus {
	case "accepted":
		err = r.handleAcceptedStatus(ctx, tx, req)
	case "rejected":
		err = r.handleRejectedStatus(ctx, tx, req)
	default:
		log.Error().Str("status", req.AcceptanceStatus).Msg("repo::AcceptListing - unsupported acceptance status")
		return errmsg.NewHttpErrors(http.StatusBadRequest).Message("Unsupported acceptance status")
	}

	return err
}

func (r *commercialRepo) handleAcceptedStatus(ctx context.Context, tx *sqlx.Tx, req *entity.AcceptListingReq) error {
	listing, err := r.AcceptListingGetListing(ctx, tx, req.Id)
	if err != nil {
		return err
	}

	err = r.AcceptListingValidateListing(req, listing)
	if err != nil {
		return err
	}

	err = r.AcceptListingUpdateListing(ctx, tx, listing, "accepted")
	if err != nil {
		return err
	}

	desc := "Admin has accepted the publication"
	err = r.AcceptListingInsertListingHistory(ctx, tx, req.Id, "admin_accepted", &desc)
	if err != nil {
		return err
	}

	return nil
}

func (r *commercialRepo) handleRejectedStatus(ctx context.Context, tx *sqlx.Tx, req *entity.AcceptListingReq) error {
	listing, err := r.AcceptListingGetListing(ctx, tx, req.Id)
	if err != nil {
		return err
	}

	err = r.AcceptListingValidateListing(req, listing)
	if err != nil {
		return err
	}

	err = r.AcceptListingReturnCredits(ctx, tx, listing)
	if err != nil {
		return err
	}

	err = r.AcceptListingUpdateListing(ctx, tx, listing, "rejected")
	if err != nil {
		return err
	}

	err = r.AcceptListingInsertListingHistory(ctx, tx, req.Id, "admin_rejected", req.RejectedReason)
	if err != nil {
		return err
	}

	return nil
}

func (r *commercialRepo) AcceptListingBeginTransaction(ctx context.Context) (*sqlx.Tx, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repo::AcceptListing - failed to begin transaction")
	}
	return tx, err
}

func (r *commercialRepo) AcceptListingHandleTransaction(tx *sqlx.Tx, err error, req *entity.AcceptListingReq) {
	if err != nil {
		if errRB := tx.Rollback(); errRB != nil {
			log.Error().Err(errRB).Any("payload", req).Msg("repo::AcceptListing - failed to rollback transaction")
		}
		return
	}
	if errCom := tx.Commit(); errCom != nil {
		log.Error().Err(errCom).Any("payload", req).Msg("repo::AcceptListing - failed to commit transaction")
	}
}

func (r *commercialRepo) AcceptListingLockListingAndCommercial(ctx context.Context, tx *sqlx.Tx, req *entity.AcceptListingReq) error {
	query := `SELECT 1 FROM commercial_listings WHERE id = ? FOR UPDATE`
	_, err := tx.ExecContext(ctx, tx.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::AcceptListing - failed to lock row")
		return err
	}

	query = `SELECT 1 FROM commercials WHERE id = (SELECT commercial_id FROM commercial_listings WHERE id = ?) FOR UPDATE`
	_, err = tx.ExecContext(ctx, tx.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::AcceptListing - failed to lock row")
		return err
	}

	return nil
}

func (r *commercialRepo) AcceptListingGetListing(ctx context.Context, tx *sqlx.Tx, listingId string) (*acceptListing, error) {
	var l acceptListing
	query := `SELECT id, commercial_id, acceptance_status, duration, is_published FROM commercial_listings WHERE id = ?`
	err := tx.GetContext(ctx, &l, tx.Rebind(query), listingId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Error().Str("listing_id", listingId).Msg("repo::AcceptListing - listing not found")
			return nil, errmsg.NewHttpErrors(http.StatusNotFound).Message("Listing not found")
		}
		log.Error().Err(err).Str("listing_id", listingId).Msg("repo::AcceptListing - failed to fetch listing")
	}
	return &l, err
}

func (r *commercialRepo) AcceptListingValidateListing(req *entity.AcceptListingReq, l *acceptListing) error {
	if l.Duration == nil {
		log.Warn().Any("payload", req).Msg("repo::AcceptListing - listing duration is nil")
		return errmsg.NewHttpErrors(http.StatusForbidden).Message("Listing duration is not set")
	}

	if !l.IsPublished {
		log.Warn().Any("payload", req).Msg("repo::AcceptListing - listing is not published")
		return errmsg.NewHttpErrors(http.StatusForbidden).Message("Listing is not published yet")
	}

	if l.Status != "idle" {
		log.Warn().Any("payload", req).Msg("repo::AcceptListing - listing is not idle")
		return errmsg.NewHttpErrors(http.StatusForbidden).Message("Listing already reviewed by admin")
	}

	return nil
}

func (r *commercialRepo) AcceptListingUpdateListing(ctx context.Context, tx *sqlx.Tx, l *acceptListing, status string) error {
	var query string
	var args []interface{}

	if status == "accepted" && l != nil {
		query = `
			UPDATE commercial_listings
			SET
				acceptance_status = ?,
				start_date = NOW(),
				end_date = NOW() + (? || ' months')::interval,
				is_edited = FALSE,
				updated_at = NOW()
			WHERE id = ?
		`
		args = []interface{}{status, *l.Duration, l.Id}
	} else {
		query = `
			UPDATE commercial_listings
			SET
				acceptance_status = ?,
				duration = NULL,
				is_published = FALSE,
				is_edited = FALSE,
				updated_at = NOW()
			WHERE id = ?
		`
		args = []interface{}{status, l.Id}
	}

	_, err := tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", l).Msg("repo::AcceptListing - failed to update listing")
	}
	return err
}

func (r *commercialRepo) AcceptListingInsertListingHistory(ctx context.Context, tx *sqlx.Tx, listingId, status string, description *string) error {
	query := `
		INSERT INTO commercial_listing_histories
		(id, listing_id, status, description)
		VALUES (?, ?, ?, ?)
	`
	_, err := tx.ExecContext(ctx, tx.Rebind(query), ulid.Make().String(), listingId, status, description)
	if err != nil {
		log.Error().Err(err).Str("listing_id", listingId).Msg("repo::AcceptListing - failed to insert history")
	}
	return err
}

func (r *commercialRepo) AcceptListingReturnCredits(ctx context.Context, tx *sqlx.Tx, l *acceptListing) error {
	query := `
		UPDATE commercials
		SET credits = credits + ?
		WHERE id = ?
	`
	_, err := tx.ExecContext(ctx, tx.Rebind(query), *l.Duration*10, l.CommercialId)
	if err != nil {
		log.Error().Err(err).Any("payload", l).Msg("repo::AcceptListing - failed to return credits")
	}

	query = `
		INSERT INTO commercial_credits_logs (commercial_id, credits, notes)
		VALUES (?, ?, ?)
	`

	_, err = tx.ExecContext(ctx, tx.Rebind(query), l.CommercialId, *l.Duration*10, "publish listing with id "+l.Id+" rejected by admin")
	if err != nil {
		log.Error().Err(err).Any("payload", l).Msg("repo::AcceptListing - failed to insert credits log")
	}

	return err
}
