package repository

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) ListEventInterests(ctx context.Context, req *dto.ListPubEventInterestRequest) (domain.EventInterestResult, error) {
	type (
		Interest struct {
			TotalData     int     `db:"total_data"`
			UserId        string  `db:"user_id"`
			Fname         string  `db:"first_name"`
			Lname         string  `db:"last_name"`
			Email         string  `db:"email"`
			ProfilePicUrl *string `db:"profile_picture_url"`
		}
	)

	var (
		res = domain.EventInterestResult{}
		arg = make(map[string]any)
	)

	res.Page = req.Page
	res.Paginate = req.Paginate
	res.Data = make([]domain.EventInterestResultList, 0)
	data := make([]Interest, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			ui.user_id,
			u.first_name,
			u.last_name,
			u.email,
			ud.profile_picture_url
		FROM
			crowners_users_interests ui
		LEFT JOIN
			users u ON u.id = ui.user_id
		LEFT JOIN
			user_details ud ON ud.user_id = ui.user_id
		LEFT JOIN
			crowners c ON c.id = ui.crowner_id
		WHERE
			ui.crowner_id = :crowner_id
	`
	arg["crowner_id"] = req.EventId

	if req.Role != "superadmin" && req.Role != "admin" {
		// this query is only for client
		// if client have this event(crowner), then they can see the interest even if the event is not visible and not accepted yet
		// if client don't have this event(crowner), then they can only see the interest if the event is visible and accepted
		query += `
			AND 1 = (
				CASE
					WHEN c.user_id = :user_id THEN 1
					WHEN c.user_id != :user_id AND c.is_visible = TRUE AND c.acceptance_status = 2 THEN 1
					ELSE 0
				END
			)
		`
		arg["user_id"] = req.UserId
	}

	if !req.WithSoftDeleted {
		query += " AND c.deleted_at IS NULL"
	}

	query += ` LIMIT :limit OFFSET :offset`
	arg["limit"] = res.Paginate
	arg["offset"] = (res.Page - 1) * res.Paginate

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListEventInterests failed to prepare named context")
		return res, err
	}

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListEventInterests failed to select context")
		return res, err
	}

	for _, d := range data {
		res.Data = append(res.Data, domain.EventInterestResultList{
			UserId:        d.UserId,
			Email:         d.Email,
			Fname:         d.Fname,
			Lname:         d.Lname,
			ProfilePicUrl: d.ProfilePicUrl,
		})
	}

	if len(data) > 0 {
		res.TotalData = data[0].TotalData
	}

	res.CountTotalPage()

	return res, nil
}

func (r *crownerRepo) ListEventRsvps(ctx context.Context, req *dto.ListPubEventRsvpsRequest) (domain.EventRsvpResult, error) {
	type (
		Rsvp struct {
			TotalData     int     `db:"total_data"`
			UserId        string  `db:"user_id"`
			Fname         string  `db:"first_name"`
			Lname         string  `db:"last_name"`
			Email         string  `db:"email"`
			ProfilePicUrl *string `db:"profile_picture_url"`
		}
	)

	var (
		res = domain.EventRsvpResult{}
		arg = make(map[string]any)
	)

	res.Page = req.Page
	res.Paginate = req.Paginate
	res.Data = make([]domain.EventRsvpResultList, 0)
	data := make([]Rsvp, 0)

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			er.user_id,
			u.first_name,
			u.last_name,
			u.email,
			ud.profile_picture_url
		FROM
			crowners_event_rsvps er
		LEFT JOIN
			crowners_event_listings el ON el.id = er.event_id
		LEFT JOIN
			crowners c ON c.id = el.crowner_id
		LEFT JOIN
			users u ON u.id = er.user_id
		LEFT JOIN
			user_details ud ON ud.user_id = er.user_id
		WHERE
			c.id = :crowner_id
	`
	arg["crowner_id"] = req.EventId

	if req.Role != "superadmin" && req.Role != "admin" {
		// this query is only for client
		// if client have this event(crowner), then they can see the rsvp even if the event is not visible and not accepted yet
		// if client don't have this event(crowner), then they can only see the rsvp if the event is visible and accepted
		query += `
			AND 1 = (
				CASE
					WHEN c.user_id = :user_id THEN 1
					WHEN c.user_id != :user_id AND c.is_visible = TRUE AND c.acceptance_status = 2 THEN 1
					ELSE 0
				END
			)
		`
		arg["user_id"] = req.UserId
	}

	if !req.WithSoftDeleted {
		query += " AND c.deleted_at IS NULL"
	}

	query += ` LIMIT :limit OFFSET :offset`
	arg["limit"] = res.Paginate
	arg["offset"] = (res.Page - 1) * res.Paginate

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListEventRsvps failed to prepare named context")
		return res, err
	}

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListEventRsvps failed to select context")
		return res, err
	}

	for _, d := range data {
		res.Data = append(res.Data, domain.EventRsvpResultList{
			UserId:        d.UserId,
			Email:         d.Email,
			Fname:         d.Fname,
			Lname:         d.Lname,
			ProfilePicUrl: d.ProfilePicUrl,
		})
	}

	if len(data) > 0 {
		res.TotalData = data[0].TotalData
	}

	res.CountTotalPage()

	return res, nil
}
