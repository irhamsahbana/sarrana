package repository

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (c *crownerRepo) ListCommunityFollowers(ctx context.Context, req *dto.ListCommunityFollowersRequest) (domain.CommunityFollowersResult, error) {
	type communityFollowerResult struct {
		TotalData int     `db:"total_data"`
		UserId    string  `db:"user_id"`
		Fname     string  `db:"first_name"`
		Lname     string  `db:"last_name"`
		Email     string  `db:"email"`
		ImgUrl    *string `db:"profile_picture_url"`
	}

	var (
		res  = domain.CommunityFollowersResult{}
		data = make([]communityFollowerResult, 0)
		arg  = make(map[string]any)
	)
	res.Page = req.Page
	res.Paginate = req.Paginate

	query := `
		SELECT
			COUNT(*) OVER() AS total_data,
			u.id AS user_id,
			u.first_name,
			u.last_name,
			u.email,
			ud.profile_picture_url
		FROM
			crowners_community_followers ccf
		LEFT JOIN
			users u ON ccf.user_id = u.id
		LEFT JOIN
			user_details ud ON u.id = ud.user_id
		LEFT JOIN
			crowners c ON ccf.community_id = c.id
		WHERE
			ccf.community_id = :id
	`
	arg["id"] = req.Id

	if req.Role != "superadmin" && req.Role != "admin" {
		// this query is only for client
		// if client have this community(crowner), then they can see the followers even if the crowner is not visible
		// if client don't have this community(crowner), then they can only see the followers if the crowner is visible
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
		query += "AND c.deleted_at IS NULL"
	}

	query += ` LIMIT :limit OFFSET :offset`
	arg["limit"] = req.Paginate
	arg["offset"] = (req.Page - 1) * req.Paginate

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListCommunityFollowers failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &data, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ListCommunityFollowers failed to select context")
		return res, err
	}

	for _, d := range data {
		res.Data = append(res.Data, domain.CommunityFollowerResult{
			UserId: d.UserId,
			Fname:  d.Fname,
			Lname:  d.Lname,
			Email:  d.Email,
			ImgUrl: d.ImgUrl,
		})
	}

	if len(data) > 0 {
		res.TotalData = data[0].TotalData
	}
	res.CountTotalPage()

	return res, nil
}
