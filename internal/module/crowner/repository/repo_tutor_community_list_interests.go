package repository

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) ListCommunityTutorInterests(ctx context.Context, req *dto.ListCommunityTutorInterestsRequest) (domain.InterestResult, error) {
	type (
		dao struct {
			TotalData     int     `db:"total_data"`
			UserId        string  `db:"user_id"`
			Fname         string  `db:"first_name"`
			Lname         string  `db:"last_name"`
			Email         string  `db:"email"`
			ProfilePicUrl *string `db:"profile_picture_url"`
		}
	)

	var (
		res = domain.InterestResult{}
		arg = make(map[string]any)
	)

	res.Page = req.Page
	res.Paginate = req.Paginate
	res.Data = make([]domain.InterestResultList, 0)
	data := make([]dao, 0)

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
	arg["crowner_id"] = req.Id

	if req.Role != "admin" && req.Role != "superadmin" {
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
		query += ` AND c.deleted_at IS NULL`
	}

	query += ` LIMIT :limit OFFSET :offset`
	arg["limit"] = res.Paginate
	arg["offset"] = (res.Page - 1) * res.Paginate

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListCommunityTutorInterests failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListCommunityTutorInterests failed to select context")
		return res, err
	}

	for _, d := range data {
		res.Data = append(res.Data, domain.InterestResultList{
			UserId:        d.UserId,
			Fname:         d.Fname,
			Lname:         d.Lname,
			Email:         d.Email,
			ProfilePicUrl: d.ProfilePicUrl,
		})
	}

	if len(data) > 0 {
		res.TotalData = data[0].TotalData
	}
	res.CountTotalPage()

	return res, nil
}
