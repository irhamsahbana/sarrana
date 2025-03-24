package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

var _ ports.AdminRepository = &admin{}

type admin struct {
	db *sqlx.DB
}

func NewAdminRepository() *admin {
	return &admin{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r admin) GetListings(ctx context.Context, req *entity.GetAdminListingsReq) (entity.GetAdminListingsResp, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.AdminListingItem
	}
	var (
		res  entity.GetAdminListingsResp
		data = make([]dao, 0, req.Paginate)
		args = make([]any, 0, 3)
	)
	res.Items = make([]entity.AdminListingItem, 0, req.Paginate)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			l.id,
			l.title,
			b.name AS business_name,
			l.image_url,
			c.name AS city,
			st.name AS province,
			CASE
				WHEN end_date < NOW() THEN 'expired'
				ELSE l.acceptance_status
			END AS acceptance_status,
			l.created_at,
			l.updated_at
		FROM business_listings l
		JOIN businesses b ON l.business_id = b.id
		JOIN cities c ON l.city_id = c.id
		JOIN states st ON c.state_id = st.id
		WHERE
			l.deleted_at IS NULL
	`

	if req.Title != "" {
		query += " AND l.title ILIKE '%' || ? || '%'"
		args = append(args, req.Title)
	}

	if req.AccStatus != "" {
		query += " AND l.acceptance_status = ?"
		args = append(args, req.AccStatus)
	}

	if req.IsEdited != "" {
		query += " AND l.is_edited = ?"
		args = append(args, req.IsEdited)
	}

	query += `
		ORDER BY l.updated_at DESC
		LIMIT ? OFFSET ?
	`
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	if err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListings - failed to get listings")
		return res, err
	}

	for _, d := range data {
		res.Meta.TotalData = d.TotalData
		res.Items = append(res.Items, d.AdminListingItem)
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (r admin) GetListing(ctx context.Context, req *entity.GetAdminListingReq) (entity.GetAdminListingResp, error) {
	var res entity.GetAdminListingResp

	query := `
		SELECT
			l.id,
			l.service_id,
			b.id AS business_id,
			c.name AS city,
			st.name AS province,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN b.name
				ELSE u.username
			END AS cmp_name,
			CASE
				WHEN b.license_url IS NOT NULL
				THEN TRUE
				ELSE FALSE
			END AS is_company,
			l.latitude,
			l.longitude,
			s.name AS service_name,
			s.is_accepted,
			l.title,
			l.description,
			l.image_url,
			CASE
				WHEN end_date < NOW() THEN 'expired'
				ELSE l.acceptance_status
			END AS acceptance_status,
			l.is_edited,
			l.duration,
			l.start_date,
			l.end_date,
			c.id as city_id,
			st.id as province_id,
			l.price,
			REPLACE(l.payment_type, '_', ' ') as payment_type_formatted,
			l.payment_type,
			l.hashtags
		FROM business_listings l
		JOIN businesses b ON l.business_id = b.id
		JOIN users u ON b.user_id = u.id
		JOIN cities c ON l.city_id = c.id
		JOIN states st ON c.state_id = st.id
		LEFT JOIN business_services s ON l.service_id = s.id
		WHERE
			l.id = ?
			AND l.deleted_at IS NULL
	`

	if err := r.db.GetContext(ctx, &res, r.db.Rebind(query), req.Id); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListing - failed to get listing")
		return res, err
	}

	return res, nil
}

func (r admin) UpdateListingStatus(ctx context.Context, req *entity.UpdateListingStatusReq) error {
	query := `
		UPDATE business_listings
		SET acceptance_status = ?
		WHERE
			id = ?
			AND deleted_at IS NULL
	`
	if _, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.AccStatus, req.Id); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::updateListingStatus - failed to update listing status")
		return err
	}

	return nil
}

func (r admin) GetRegistries(ctx context.Context, req *entity.GetAdminRegistriesReq) (entity.GetAdminRegistriesResp, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.AdminRegistryItem
	}
	var (
		res  entity.GetAdminRegistriesResp
		data = make([]dao, 0, req.Paginate)
		args = make([]any, 0, 3)
	)
	res.Items = make([]entity.AdminRegistryItem, 0, req.Paginate)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			b.id,
			b.name,
			b.acceptance_status,
			c.name AS city,
			st.name AS province,
			CASE
				WHEN b.license_url IS NOT NULL THEN TRUE
				ELSE FALSE
			END AS is_company,
			b.created_at
		FROM businesses b
		JOIN users u ON b.user_id = u.id
		JOIN cities c ON b.city_id = c.id
		JOIN states st ON c.state_id = st.id
		WHERE
			b.deleted_at IS NULL
			AND u.email_verified_at IS NOT NULL
	`

	if req.Name != "" {
		query += " AND b.name ILIKE '%' || ? || '%'"
		args = append(args, req.Name)
	}

	if req.IsCompany != "" {
		if req.IsCompany == "true" {
			query += " AND b.license_url IS NOT NULL"
		} else {
			query += " AND b.license_url IS NULL"
		}
	}

	if req.AccStatus != "" {
		query += " AND b.acceptance_status = ?"
		args = append(args, req.AccStatus)
	}

	query += `
		ORDER BY ` + req.SortBy + ` ` + req.SortType + `
		LIMIT ? OFFSET ?
	`
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	if err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetRegistries - failed to get registries")
		return res, err
	}

	for _, d := range data {
		res.Meta.TotalData = d.TotalData
		res.Items = append(res.Items, d.AdminRegistryItem)
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (r admin) GetRegistry(ctx context.Context, req *entity.GetAdminRegistryReq) (entity.GetAdminRegistryResp, error) {
	var res entity.GetAdminRegistryResp

	query := `
		SELECT
			b.id,
			b.business_number,
			c.name AS city,
			st.name AS province,
			b.name,
			b.address,
			u.email,
			b.phone_number,
			b.license_url,
			b.image_url,
			b.acceptance_status,
			b.document_url,
			b.latitude,
			b.longitude,
			b.about
		FROM businesses b
		JOIN users u ON b.user_id = u.id
		JOIN cities c ON b.city_id = c.id
		JOIN states st ON c.state_id = st.id
		WHERE
			b.id = ?
			AND b.deleted_at IS NULL
	`

	if err := r.db.GetContext(ctx, &res, r.db.Rebind(query), req.Id); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetRegistry - failed to get registry")
		return res, err
	}

	return res, nil
}

func (r admin) UpdateRegistryAccStatus(ctx context.Context, req *entity.UpdateRegistryAccStatusReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryAccStatus - failed to begin transaction")
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE businesses
		SET acceptance_status = ?
		WHERE
			id = ?
			AND deleted_at IS NULL
	`
	if _, err := tx.ExecContext(ctx, tx.Rebind(query), req.AccStatus, req.Id); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryAccStatus - failed to update registry acceptance status")
		return err
	}

	var isCompany bool
	query = `
		SELECT
			CASE
				WHEN license_url IS NOT NULL THEN TRUE
				ELSE FALSE
			END AS is_company
		FROM businesses
		WHERE id = ?
		AND deleted_at IS NULL
		FOR UPDATE
	`

	if err := tx.GetContext(ctx, &isCompany, tx.Rebind(query), req.Id); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryAccStatus - failed to get company status")
		return err
	}

	if req.AccStatus == "approved" && isCompany {
		// check if company already has registration_rewards in business_rewards
		var exist bool
		query = `
			SELECT EXISTS(
				SELECT 1
				FROM business_rewards
				WHERE business_id = ?
				AND code = 'registration_rewards'
			)
		`

		if err := tx.GetContext(ctx, &exist, tx.Rebind(query), req.Id); err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryAccStatus - failed to check if registration_rewards exist")
			return err
		}

		// if not exist, insert registration_rewards
		if !exist {
			query = `
				INSERT INTO business_rewards (id, business_id, code, credits)
				VALUES (?, ?, 'registration_rewards', 100)
			`
			if _, err := tx.ExecContext(ctx, tx.Rebind(query), ulid.Make().String(), req.Id); err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryAccStatus - failed to insert registration_rewards")
				return err
			}

			// add credits into businesses
			query = `
				UPDATE businesses
				SET credits = COALESCE(credits, 0) + 100
				WHERE id = ?
				AND deleted_at IS NULL
			`

			if _, err := tx.ExecContext(ctx, tx.Rebind(query), req.Id); err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryAccStatus - failed to add credits")
				return err
			}

			// add business_credits_logs
			query = `
				INSERT INTO business_credits_logs (business_id, credits, notes)
				VALUES (?, 100, 'registration_rewards')
			`

			if _, err := tx.ExecContext(ctx, tx.Rebind(query), req.Id); err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryAccStatus - failed to add business_credits_logs")
				return err
			}
		}
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateRegistryAccStatus - failed to commit transaction")
		return err
	}

	return nil
}

func (r admin) CreateService(ctx context.Context, req *entity.CreateServiceReq) error {
	var exist bool
	queryCheck := `
		SELECT EXISTS(
			SELECT 1
			FROM business_services
			WHERE UPPER(name) = UPPER(?)
		)
	`

	err := r.db.GetContext(ctx, &exist, r.db.Rebind(queryCheck), req.Name)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateService - Failed to check if service name exists")
		return err
	}

	if exist {
		log.Warn().Any("payload", req).Msg("repo::CreateService - Service name already exists")
		return errmsg.NewHttpErrors(409).Add("name", "service name already exists")
	}

	query := `INSERT INTO business_services (id, name, is_accepted) VALUES (?, ?, TRUE)`
	_, err = r.db.ExecContext(ctx, r.db.Rebind(query), ulid.Make().String(), req.Name)
	if err != nil {
		log.Error().Err(err).Msg("repo::CreateService - Failed to create commercial service")
		return err
	}

	return nil
}

func (r admin) UpdateService(ctx context.Context, req *entity.UpdateServiceReq) error {
	// checking if there is same service name, except the current service
	var exist bool
	queryCheck := `
		SELECT EXISTS(
			SELECT 1
			FROM business_services
			WHERE UPPER(name) = UPPER(?)
			AND id != ?
		)
	`

	err := r.db.GetContext(ctx, &exist, r.db.Rebind(queryCheck), req.Name, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateService - Failed to check if service name exists")
		return err
	}

	if exist {
		return errmsg.NewHttpErrors(409).Add("name", "service name already exists")
	}

	query := `
		UPDATE business_services
		SET
			name = ?,
			is_accepted = ?
		WHERE id = ?`
	_, err = r.db.ExecContext(ctx, r.db.Rebind(query), req.Name, req.IsAccepted, req.Id)
	if err != nil {
		log.Error().Err(err).Msg("repo::UpdateService - Failed to update commercial service")
		return err
	}

	return nil
}

func (r admin) DeleteService(ctx context.Context, req *entity.DeleteServiceReq) error {
	query := `
		UPDATE business_services
		SET
			deleted_at = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.Id)
	if err != nil {
		log.Warn().Err(err).Any("payload", req).Msg("repo::DeleteService - Failed to delete service")
		return err
	}

	return nil
}

func (r admin) CreateDocsRequest(ctx context.Context, req *entity.CreateAdminRegistryDocsRequest) error {
	isExist := false
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM businesses
			WHERE id = ?
			AND deleted_at IS NULL
		)
	`

	err := r.db.GetContext(ctx, &isExist, r.db.Rebind(query), req.RegistryId)
	if err != nil {
		if err != sql.ErrNoRows {
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateDocsRequest - failed to check if business exists")
			return err
		}
		return errmsg.NewHttpErrors(404).Add("id", "business not found").Message("Business not found")
	}

	query = `
		INSERT INTO notifications (
			id, notifier_user_id, notified_user_id, entity_id, entity_type, title, message, link
		) VALUES (
			?, ?,
			(SELECT user_id FROM businesses WHERE id = ? AND deleted_at IS NULL),
			?, ?, ?, ?, ?)
	`

	_, err = r.db.ExecContext(ctx, r.db.Rebind(query),
		ulid.Make().String(),
		req.UserId,
		req.RegistryId,
		req.RegistryId,
		"businesses",
		"New Document Request",
		req.Msg,
		"{{businesses_base_url}}/user",
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateDocsRequest - failed to create document request")
		return err
	}

	return nil
}

func (r admin) DeleteListing(ctx context.Context, req *entity.AdminDeleteListingReq) error {
	query := `
		UPDATE business_listings
		SET deleted_at = NOW()
		WHERE
			id = ?
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeletListing - Failed to delete")
		return err
	}

	return nil
}

func (r admin) DeleteRegistry(ctx context.Context, req *entity.AdminDeleteRegistryReq) error {
	query := `
		UPDATE businesses
		SET deleted_at = NOW()
		WHERE
			id = ?
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeletRegistry - Failed to delete")
		return err
	}

	return nil
}

func (r admin) UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error {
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

	args := []any{
		req.Title, req.Price, req.PaymentType, pq.Array(req.Hashtags),
		req.Desc, req.ServiceId, req.CityId, req.Lat, req.Lon,
	}

	fmt.Printf("execute")

	query := `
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
	// Add image fields if provided
	if req.Img != "" {
		query += `
			image_url = ?,
			image_filename = ?,
		`
		args = append(args, req.Img, req.ImgFilename)
	}

	query += `
			updated_at = NOW()
		WHERE
			id = ?
			AND deleted_at IS NULL
	`
	args = append(args, req.Id)

	// Execute the update query
	_, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("Failed to update listing")
	}

	return err
}
