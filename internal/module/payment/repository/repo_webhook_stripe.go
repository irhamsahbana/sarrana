package repository

import (
	"codebase-app/internal/module/payment/entity"
	"codebase-app/pkg/types/event"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *paymentRepo) HandlePayment(ctx context.Context, req *entity.StripeWebhookData) (entity.PaymentResult, error) {
	var invoiceNumber string
	var status string = req.Status
	var res entity.PaymentResult

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req.PaymentId).Msg("repo::HandleListingPayment - Failed to begin transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				log.Error().Err(rollbackErr).Any("payload", req.PaymentId).Msg("repo::HandleListingPayment - Failed to rollback transaction")
			}
			return
		}

		if commitErr := tx.Commit(); commitErr != nil {
			log.Error().Err(commitErr).Any("payload", req.PaymentId).Msg("repo::HandleListingPayment - Failed to commit transaction")
			err = commitErr
		}
	}()

	if status == "complete" {
		status = "paid"

		err = lockTableAndData(tx, ctx, req.PaymentId)
		if err != nil {
			return res, err
		}

		invoiceNumber, err = getLastInvoiceNumber(tx, ctx, req.PaymentId)
		if err != nil {
			return res, err
		}

		invoiceNumber = generateInvoiceNumber(invoiceNumber)

		// for buying credits
		if req.ListingId == "" {
			err = addBusinessCredits(tx, ctx, req.PaymentId)
			if err != nil {
				return res, err
			}

			err = createCreditsLog(tx, ctx, req.PaymentId)
			if err != nil {
				return res, err
			}
		} else { // for direct payment for a listing
			err = updateListingByDirectPayment(tx, ctx, req.ListingId, req.Duration)
			if err != nil {
				return res, err
			}

			err = updateListingHistory(ctx, tx, req.ListingId)
			if err != nil {
				return res, err
			}

			err = r.publishListingModeration(ctx, req.ListingId)
			if err != nil {
				return res, err
			}
		}

		err = getPaymentDetail(ctx, tx, req, &res)
		if err != nil {
			return res, err
		}

		res.Ev.Invoice = invoiceNumber
		res.Ev.Email = req.Email
	}

	err = updatePaymentStatus(tx, ctx, &res, status, invoiceNumber, req.Email, req.PaymentId)
	if err != nil {
		return res, err
	}

	return res, nil
}

func lockTableAndData(tx *sqlx.Tx, ctx context.Context, paymentId string) error {
	query := `LOCK TABLE payments IN ACCESS EXCLUSIVE MODE`
	if _, err := tx.ExecContext(ctx, query); err != nil {
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleListingPayment - Failed to lock table")
		return err
	}

	queryLockBusiness := `
		WITH business_user_id AS (
			SELECT user_id
			FROM payments
			WHERE id = ?
		)
		SELECT 1 FROM businesses WHERE user_id = (SELECT user_id FROM business_user_id) FOR UPDATE
	`

	if _, err := tx.ExecContext(ctx, tx.Rebind(queryLockBusiness), paymentId); err != nil {
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleListingPayment - Failed to lock commercial")
		return err
	}

	return nil
}

func getLastInvoiceNumber(tx *sqlx.Tx, ctx context.Context, paymentId string) (string, error) {
	var invoiceNumber string
	query := `
		SELECT invoice_number
		FROM payments
		WHERE paid_at IS NOT NULL
		ORDER BY created_at DESC
		LIMIT 1
	`
	if err := tx.GetContext(ctx, &invoiceNumber, tx.Rebind(query)); err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleListingPayment - Failed to query")
		return "", err
	}
	return invoiceNumber, nil
}

func generateInvoiceNumber(lastInvoiceNumber string) string {
	currentYear := time.Now().UTC().Year()
	invoicePrefix := fmt.Sprintf("INV-%d", currentYear)

	if lastInvoiceNumber == "" || !strings.HasPrefix(lastInvoiceNumber, invoicePrefix) {
		return fmt.Sprintf("%s000001", invoicePrefix)
	}

	invoiceNum, err := strconv.Atoi(lastInvoiceNumber[len(invoicePrefix):])
	if err != nil {
		log.Error().Err(err).Msg("repo::HandleListingPayment - Failed to parse invoice number")
		return ""
	}
	invoiceNum++
	return fmt.Sprintf("%s%06d", invoicePrefix, invoiceNum)
}

func updatePaymentStatus(
	tx *sqlx.Tx,
	ctx context.Context,
	res *entity.PaymentResult,
	status, invoiceNumber, email, paymentId string,
) error {
	query := `
		UPDATE payments
		SET status = ?,
	`
	if status == "paid" {
		query += `
			paid_at = NOW(),
			invoice_number = ?,
			payment_email = ?,
		`

		// format 2025-01-13T03:30:49.918915Z
		res.Ev.PaidAt = time.Now().UTC().Format("2006-01-02T15:04:05.000000Z")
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
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleListingPayment - Failed to update")
	}
	return err
}

func addBusinessCredits(tx *sqlx.Tx, ctx context.Context, paymentId string) error {
	queryCredits := `
		UPDATE businesses
		SET credits = credits + (SELECT credits FROM payments WHERE id = ? AND deleted_at IS NULL)
		WHERE
			user_id = (
				SELECT user_id
				FROM payments
				WHERE id = ?
			)
	`

	if _, err := tx.ExecContext(ctx, tx.Rebind(queryCredits), paymentId, paymentId); err != nil {
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleListingPayment - Failed to update credits")
		return err
	}

	return nil
}

func createCreditsLog(tx *sqlx.Tx, ctx context.Context, paymentId string) error {
	query := `
		INSERT INTO business_credits_logs (
			business_id,
			credits,
			notes
		) VALUES (
			(
				SELECT
					b.id
				FROM
					payments p
				LEFT JOIN businesses b ON p.user_id = b.user_id
				WHERE
					p.id = ?
			),
			(
				SELECT
					COALESCE(SUM(total_amount), 0)
				FROM
					payment_items
				WHERE
					payment_id = ?
			),
			'purchased business plan'
		)
	`

	if _, err := tx.ExecContext(ctx, tx.Rebind(query), paymentId, paymentId); err != nil {
		log.Error().Err(err).Any("payload", paymentId).Msg("repo::HandleListingPayment - Failed to insert credits log")
		return err
	}

	return nil
}

func updateListingByDirectPayment(tx *sqlx.Tx, ctx context.Context, listingId string, duration int) error {
	query := `
		UPDATE business_listings
		SET
			updated_at = NOW(),
			duration = ?,
			acceptance_status = 'in_system_review',
			expiring_monitoring_at = NULL
		WHERE id = ?
	`

	if _, err := tx.ExecContext(ctx, tx.Rebind(query), duration, listingId); err != nil {
		log.Error().Err(err).Any("payload", listingId).Msg("repo::HandleListingPayment - Failed to update listing")
		return err
	}

	return nil
}

func updateListingHistory(ctx context.Context, tx *sqlx.Tx, listingId string) error {
	query := `INSERT INTO business_listing_histories (id, listing_id, status) VALUES (?, ?, ?)`
	if _, err := tx.ExecContext(ctx, tx.Rebind(query),
		ulid.Make().String(),
		listingId,
		"user_published_directly",
	); err != nil {
		log.Error().Err(err).Any("payload", listingId).Msg("repo::HandleListingPayment - Failed to log listing history")
		return err
	}

	return nil
}

func getPaymentDetail(
	ctx context.Context,
	tx *sqlx.Tx,
	req *entity.StripeWebhookData,
	res *entity.PaymentResult,
) error {
	// get client business name and business number
	query := `
		SELECT
			name,
			business_number,
			phone_number
		FROM businesses
		WHERE user_id = (
			SELECT user_id
			FROM payments
			WHERE id = ?
		)
	`

	if err := tx.GetContext(ctx, &res.Ev, tx.Rebind(query), req.PaymentId); err != nil {
		log.Error().Err(err).Any("payload", req.PaymentId).Msg("repo::HandleListingPayment - Failed to get payment detail")
		return err
	}

	// get total amount of all items
	queryTotalAmount := `
		SELECT
			amount
		FROM payments
		WHERE id = ?
	`

	if err := tx.GetContext(ctx, &res.Ev, tx.Rebind(queryTotalAmount), req.PaymentId); err != nil {
		log.Error().Err(err).Any("payload", req.PaymentId).Msg("repo::HandleListingPayment - Failed to get total amount")
		return err
	}

	// get payment items
	queryItems := `
		SELECT
			name,
			per_item_amount,
			qty,
			total_amount
		FROM payment_items
		WHERE payment_id = ?
	`

	if err := tx.SelectContext(ctx, &res.Ev.Descs, tx.Rebind(queryItems), req.PaymentId); err != nil {
		log.Error().Err(err).Any("payload", req.PaymentId).Msg("repo::HandleListingPayment - Failed to get payment items")
		return err
	}

	return nil
}

func (r *paymentRepo) publishListingModeration(ctx context.Context, listingId string) error {
	var (
		pub     = r.listingPublisher
		payload = event.ListingModerationEventPayload{
			Id: listingId,
		}
	)

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Any("payload", payload).Msg("repo::publishListingModeration - Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, event.SubjectListingModeration, payloadBytes)
	if err != nil {
		log.Error().Err(err).Any("payload", payload).Msg("repo::publishListingModeration - Error while publishing message")
		return err
	}

	return nil
}
