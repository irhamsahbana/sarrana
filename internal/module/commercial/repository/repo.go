package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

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

func (r *commercialRepo) GetCommercialServices(ctx context.Context, req *entity.GetCommercialServicesReq) ([]entity.CommercialService, error) {
	var result = make([]entity.CommercialService, 0)

	query := `
		SELECT
			*
		FROM
			commercial_services
		WHERE
		 	1 = 1
	`

	if req.IsAccepted {
		query += `
			AND is_accepted = TRUE
			ORDER BY name ASC
		`
	} else {
		query += `
			ORDER BY name ASC
		`
	}

	err := r.db.SelectContext(ctx, &result, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetCommercialServices - Failed to query")
		return nil, err
	}

	return result, nil
}

func (r *commercialRepo) GetCommercialPlans(ctx context.Context) ([]entity.CommercialPlan, error) {
	var result = make([]entity.CommercialPlan, 0)

	query := `
		SELECT
			id, name, price, credits, is_static
		FROM
			commercial_plans
		WHERE
			duration IS NULL
		ORDER BY id ASC
	`

	err := r.db.SelectContext(ctx, &result, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetCommercialPlans - Failed to query")
		return nil, err
	}

	return result, nil
}

func (r *commercialRepo) UpdateAcceptanceStatus(ctx context.Context, req *entity.UpdateAcceptanceStatusReq) error {
	query := `
		UPDATE commercial_listings
		SET acceptance_status = ?
		WHERE
			id = ?
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.AcceptanceStatus, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateAcceptanceStatus - Failed to update")
		return err
	}

	return nil
}

func (r *commercialRepo) GetCommercials(ctx context.Context, req *entity.GetCommercialsReq) (entity.GetCommercialsRes, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.CommercialItem
	}

	var (
		res  entity.GetCommercialsRes
		data []dao
		args = make([]interface{}, 0)
	)
	res.Items = make([]entity.CommercialItem, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			c.id,
			c.name,
			ci.name AS city,
			st.name AS province,
			cs.name AS service_name,
			cs.is_accepted,
			c.created_at
		FROM
			commercials c
		JOIN cities ci ON c.city_id = ci.id
		JOIN states st ON ci.state_id = st.id
		JOIN commercial_services cs ON c.service_id = cs.id
		WHERE
			c.deleted_at IS NULL
	`

	if req.Name != "" {
		query += ` AND c.name ILIKE ?`
		args = append(args, "%"+req.Name+"%")
	}

	if req.ServiceId != "" {
		query += ` AND c.service_id = ?`
		args = append(args, req.ServiceId)
	}

	sortByMap := map[string]string{
		"name":       "c.name",
		"created_at": "c.created_at",
	}

	sortTypeMap := map[string]string{
		"asc":  "ASC",
		"desc": "DESC",
	}

	query += ` ORDER BY ` + sortByMap[req.SortBy] + ` ` + sortTypeMap[req.SortType]

	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetCommercials - Failed to query")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.CommercialItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (r *commercialRepo) GetCommercial(ctx context.Context, req *entity.GetCommercialReq) (entity.GetCommercialRes, error) {
	var res entity.GetCommercialRes

	query := `
		SELECT
			c.name,
			c.address,
			ci.name AS city,
			st.name AS province,
			c.phone_number,
			c.business_license,
			c.image_url,
			c.latitude,
			c.longitude,
			c.about,
			cs.id AS service_id,
			cs.name AS service_name,
			cs.is_accepted,
			c.created_at
		FROM
			commercials c
		JOIN cities ci ON c.city_id = ci.id
		JOIN states st ON ci.state_id = st.id
		JOIN commercial_services cs ON c.service_id = cs.id
		WHERE
			c.deleted_at IS NULL
			AND c.id = ?
	`

	err := r.db.GetContext(ctx, &res, r.db.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetCommercial - Failed to query")
		return res, err
	}

	return res, nil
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
