package repository

import (
	"codebase-app/internal/module/commercial/entity"
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *commercialRepo) HandleCommercialPayment(ctx context.Context, req *entity.StripeWebhookData) error {
	var invoiceNumber string
	var status string = req.Status

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req.PaymentId).Msg("repo::HandleCommercialPayment - Failed to begin transaction")
		return err
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				log.Error().Err(rollbackErr).Any("payload", req.PaymentId).Msg("repo::HandleCommercialPayment - Failed to rollback transaction")
			}
			return
		}

		if commitErr := tx.Commit(); commitErr != nil {
			log.Error().Err(commitErr).Any("payload", req.PaymentId).Msg("repo::HandleCommercialPayment - Failed to commit transaction")
			err = commitErr
		}
	}()

	if status == "complete" {
		status = "paid"

		err = lockTableAndData(tx, ctx, req.PaymentId)
		if err != nil {
			return err
		}

		invoiceNumber, err = getLastInvoiceNumber(tx, ctx, req.PaymentId)
		if err != nil {
			return err
		}

		invoiceNumber = generateInvoiceNumber(invoiceNumber)

		// for non direct payment / using credits
		if req.ListingId == "" {
			err = addCommercialCredits(tx, ctx, req.PaymentId)
			if err != nil {
				return err
			}

			err = createCreditsLog(tx, ctx, req.PaymentId)
			if err != nil {
				return err
			}
		} else { // for direct payment
			err = updateListingByDirectPayment(tx, ctx, req.ListingId, req.Duration)
			if err != nil {
				return err
			}

			err = updateListingHistory(ctx, tx, req.ListingId)
		}
	}

	err = updatePaymentStatus(tx, ctx, status, invoiceNumber, req.Email, req.PaymentId)
	if err != nil {
		return err
	}

	return nil
}

func lockTableAndData(tx *sqlx.Tx, ctx context.Context, paymentId string) error {
	query := `LOCK TABLE commercial_payments IN ACCESS EXCLUSIVE MODE`
	if _, err := tx.ExecContext(ctx, query); err != nil {
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleCommercialPayment - Failed to lock table")
		return err
	}

	queryLockCommercial := `
		WITH commercial_user_id AS (
			SELECT user_id
			FROM commercial_payments
			WHERE id = ?
		)
		SELECT 1 FROM commercials WHERE user_id = (SELECT user_id FROM commercial_user_id) FOR UPDATE
	`

	if _, err := tx.ExecContext(ctx, tx.Rebind(queryLockCommercial), paymentId); err != nil {
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleCommercialPayment - Failed to lock commercial")
		return err
	}

	return nil
}

func getLastInvoiceNumber(tx *sqlx.Tx, ctx context.Context, paymentId string) (string, error) {
	var invoiceNumber string
	query := `
		SELECT invoice_number
		FROM commercial_payments
		WHERE paid_at IS NOT NULL
		ORDER BY created_at DESC
		LIMIT 1
	`
	if err := tx.GetContext(ctx, &invoiceNumber, tx.Rebind(query)); err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleCommercialPayment - Failed to query")
		return "", err
	}
	return invoiceNumber, nil
}

func generateInvoiceNumber(lastInvoiceNumber string) string {
	currentYear := time.Now().UTC().Year()
	invoicePrefix := fmt.Sprintf("CROWNER-INV-%d", currentYear)

	if lastInvoiceNumber == "" || !strings.HasPrefix(lastInvoiceNumber, invoicePrefix) {
		return fmt.Sprintf("%s000001", invoicePrefix)
	}

	invoiceNum, err := strconv.Atoi(lastInvoiceNumber[len(invoicePrefix):])
	if err != nil {
		log.Error().Err(err).Msg("repo::HandleCommercialPayment - Failed to parse invoice number")
		return ""
	}
	invoiceNum++
	return fmt.Sprintf("%s%06d", invoicePrefix, invoiceNum)
}

func updatePaymentStatus(tx *sqlx.Tx, ctx context.Context, status, invoiceNumber, email, paymentId string) error {
	query := `
		UPDATE commercial_payments
		SET status = ?,
	`
	if status == "paid" {
		query += `
			paid_at = NOW(),
			invoice_number = ?,
			payment_email = ?,
		`
	}
	query += `
		updated_at = NOW()
		WHERE id = ?
	`

	var err error
	if status == "paid" {
		_, err = tx.ExecContext(ctx, tx.Rebind(query), status, invoiceNumber, email, paymentId)
	} else {
		_, err = tx.ExecContext(ctx, tx.Rebind(query), status, paymentId)
	}
	if err != nil {
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleCommercialPayment - Failed to update")
	}
	return err
}

func addCommercialCredits(tx *sqlx.Tx, ctx context.Context, paymentId string) error {
	queryCredits := `
		WITH aggregate_credit AS (
			SELECT
				COALESCE(SUM(total_amount), 0) AS total_credits
			FROM
				commercial_payment_items
			WHERE
				payment_id = ?
		)
		UPDATE commercials
		SET credits = credits + (SELECT total_credits FROM aggregate_credit)
		WHERE
			user_id = (
				SELECT user_id
				FROM commercial_payments
				WHERE id = ?
			)
	`

	if _, err := tx.ExecContext(ctx, tx.Rebind(queryCredits), paymentId, paymentId); err != nil {
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleCommercialPayment - Failed to update credits")
		return err
	}

	return nil
}

func createCreditsLog(tx *sqlx.Tx, ctx context.Context, paymentId string) error {
	query := `
		INSERT INTO commercial_credits_logs (
			commercial_id,
			credits,
			notes
		) VALUES (
			(
				SELECT
					c.id
				FROM
					commercial_payments cp
				LEFT JOIN commercials c ON cp.user_id = c.user_id
				WHERE
					cp.id = ?
			),
			(
				SELECT
					COALESCE(SUM(total_amount), 0)
				FROM
					commercial_payment_items
				WHERE
					payment_id = ?
			),
			'purchased commercial plan'
		)
	`

	if _, err := tx.ExecContext(ctx, tx.Rebind(query), paymentId, paymentId); err != nil {
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleCommercialPayment - Failed to insert credits log")
		return err
	}

	return nil
}

func updateListingByDirectPayment(tx *sqlx.Tx, ctx context.Context, listingId string, duration int) error {
	query := `
		UPDATE commercial_listings
		SET
			updated_at = NOW(),
			duration = ?,
			is_published = TRUE
		WHERE id = ?
	`

	if _, err := tx.ExecContext(ctx, tx.Rebind(query), duration, listingId); err != nil {
		log.Error().Err(err).Any("payload", listingId).Msg("repo::HandleCommercialPayment - Failed to update listing")
		return err
	}

	return nil
}

func updateListingHistory(ctx context.Context, tx *sqlx.Tx, listingId string) error {
	query := `INSERT INTO commercial_listing_histories (id, listing_id, status) VALUES (?, ?, ?)`
	if _, err := tx.ExecContext(ctx, tx.Rebind(query),
		ulid.Make().String(),
		listingId,
		"user_published_directly",
	); err != nil {
		log.Error().Err(err).Any("payload", listingId).Msg("repo::HandleCommercialPayment - Failed to log listing history")
		return err
	}

	return nil
}
