package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) GetListingInterests(ctx context.Context, req *entity.GetListingInterestReq) (entity.GetListingInterestResp, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.ListingInterestItem
	}
	var (
		res  entity.GetListingInterestResp
		data = make([]dao, 0)
		args = make([]interface{}, 0)
	)
	res.Items = make([]entity.ListingInterestItem, 0)

	query := `
		WITH owner AS (
			SELECT c.user_id
			FROM business_listings cl
			JOIN businesses c ON cl.business_id = c.id
			WHERE cl.id = ?
		)
		SELECT
			COUNT(*) OVER() AS total_data,
			cui.user_id,
			u.email,
			u.first_name,
			u.last_name,
			ud.profile_picture_url
		FROM
			business_user_interests cui
		JOIN
			users u ON cui.user_id = u.id
		LEFT JOIN
			user_details ud ON u.id = ud.user_id
		WHERE
			cui.listing_id = ?
			AND ((SELECT user_id FROM owner) = ?)
	`
	args = append(args, req.ListingId, req.ListingId, req.UserId)

	query += `LIMIT ? OFFSET ?`
	args = append(args, req.Paginate, (req.Page-1)*req.Paginate)

	if err := r.db.SelectContext(ctx, &data, r.db.Rebind(query), args...); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListingInterests - failed to get listing interests")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.ListingInterestItem)
	}

	if len(data) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (r *businessRepo) CreateInterestToListing(ctx context.Context, req *entity.ToggleListingInterestReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateInterestToListing - failed to begin transaction")
		return err
	}
	defer tx.Rollback()

	type listing struct {
		IsOwner    bool   `db:"is_owner"`
		BusinessId string `db:"business_id"`
	}

	// lock the listing for update
	var l listing
	query := `SELECT 1 FROM business_listings WHERE id = ? AND deleted_at IS NULL FOR UPDATE`

	if _, err := tx.ExecContext(ctx, tx.Rebind(query), req.ListingId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateInterestToListing - failed to lock listing")
		return err
	}

	// check if user is the owner of the listing, if yes then return error
	query = `
		WITH business AS (
			SELECT
				id AS business_id,
				user_id
			FROM
				businesses
			WHERE id = (SELECT business_id FROM business_listings WHERE id = ?)
		)
		SELECT
			((SELECT user_id FROM business) = ?) AS is_owner,
			(SELECT business_id FROM business) AS business_id
	`
	if err := tx.GetContext(ctx, &l, tx.Rebind(query), req.ListingId, req.UserId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateInterestToListing - failed to check listing owner")
		return err
	}

	if l.IsOwner {
		log.Error().Any("payload", req).Msg("repo::CreateInterestToListing - user is the owner of the listing")
		return errmsg.NewHttpErrors(400).Message("You can't interested in your own listing")
	}

	// check if user already interested or not, if yes then return error
	var interestExist bool
	query = `
		SELECT EXISTS(
			SELECT 1
			FROM business_listing_user_interests
			WHERE
				business_id = (SELECT id FROM businesses WHERE user_id = ?)
				AND listing_id = ?
		)
	`

	if err := tx.GetContext(ctx, &interestExist, tx.Rebind(query), req.UserId, req.ListingId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateInterestToListing - failed to check existing interest")
		return err
	}

	log.Debug().Bool("interestExist", interestExist).Any("payload", req).Any("listing", l).Msg("repo::CreateInterestToListing - check existing interest")

	if interestExist {
		log.Warn().Any("payload", req).Msg("repo::CreateInterestToListing - user already interested")
		return errmsg.NewHttpErrors(400).Message("You are already interested in this listing")
	}

	// insert the interest
	query = `INSERT INTO business_listing_user_interests (id, business_id, listing_id) VALUES (?, (SELECT id FROM businesses WHERE user_id = ?), ?)`
	if _, err := tx.ExecContext(ctx, tx.Rebind(query), ulid.Make().String(), req.UserId, req.ListingId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateInterestToListing - failed to insert interest")
		return err
	}

	// update the listing interest count
	query = `UPDATE business_listings SET interest_counter = interest_counter + 1 WHERE id = ?`
	if _, err := tx.ExecContext(ctx, tx.Rebind(query), req.ListingId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateInterestToListing - failed to update listing interest count")
		return err
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateInterestToListing - failed to commit transaction")
		return err
	}

	return nil
}

func (r *businessRepo) DeleteInterestToListing(ctx context.Context, req *entity.ToggleListingInterestReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteInterestToListing - failed to begin transaction")
		return err
	}
	defer tx.Rollback()

	// check if existing interest
	var interestExist bool
	query := `
		SELECT EXISTS(
			SELECT 1
			FROM business_listing_user_interests
			WHERE
				business_id = (SELECT id FROM businesses WHERE user_id = ?)
				AND listing_id = ?
		)
	`

	if err := tx.GetContext(ctx, &interestExist, tx.Rebind(query), req.UserId, req.ListingId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteInterestToListing - failed to check existing interest")
		return err
	}

	if !interestExist {
		log.Warn().Any("payload", req).Msg("repo::DeleteInterestToListing - user not interested")
		return errmsg.NewHttpErrors(400).Message("You are not interested in this listing")
	}

	// delete the interest
	query = `DELETE FROM business_listing_user_interests WHERE business_id = (SELECT id FROM businesses WHERE user_id = ?) AND listing_id = ?`
	if _, err := tx.ExecContext(ctx, tx.Rebind(query), req.UserId, req.ListingId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteInterestToListing - failed to delete interest")
		return err
	}

	// update the listing interest count
	query = `UPDATE business_listings SET interest_counter = interest_counter - 1 WHERE id = ?`
	if _, err := tx.ExecContext(ctx, tx.Rebind(query), req.ListingId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteInterestToListing - failed to update listing interest count")
		return err
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteInterestToListing - failed to commit transaction")
		return err
	}

	return nil
}
