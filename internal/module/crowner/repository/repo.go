package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/ports"
	"codebase-app/pkg/errmsg"
	"database/sql"

	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type crownerRepo struct {
	db      *sqlx.DB
	storage *s3.Client
}

func NewCrownerRepo() ports.CrownerRepository {
	return &crownerRepo{
		db:      adapter.Adapters.CrownersPostgres,
		storage: adapter.Adapters.CrownersStorage,
	}
}

func (r *crownerRepo) UpdateVisibility(ctx context.Context, req *dto.UpdateVisibilityRequest) error {
	var (
		arg = make(map[string]any)
	)

	query := `
		UPDATE
			crowners
		SET
			is_visible = :is_visible,
			updated_at = NOW()
		WHERE
			id = :id
			AND deleted_at IS NULL
	`
	arg["id"] = req.EventId
	arg["is_visible"] = req.Visibility

	if req.Role != "superadmin" && req.Role != "admin" {
		query += "AND user_id = :user_id"
		arg["user_id"] = req.UserId
	}

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateVisibility failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateVisibility failed to execute named context")
		return err
	}

	return nil
}

func (c *crownerRepo) UpdateCommunity(ctx context.Context, req *dto.UpdateCommunityRequest) error {
	panic("TODO: Implement")
}

func (c *crownerRepo) DetailCommunity(ctx context.Context, req *dto.DetailCommunityRequest) (domain.DetailCommunityResult, error) {
	var (
		arg = make(map[string]any)
		res = domain.DetailCommunityResult{}
	)
	query := `
		SELECT
			c.id,
			c.city_id,
			ct.state_id AS province_id,
			c.title,
			ct.name AS city,
			st.name AS province,
			c.address,
			c.latitude,
			c.longitude,
			c.about,
			c.acceptance_status,
			c.is_visible,
			c.image_url,
			c.image_filename,
			c.created_at,
			c.updated_at,
			ccl.follower_counter
		FROM
			crowners c
		LEFT JOIN
			crowners_community_listings ccl ON c.id = ccl.crowner_id
		LEFT JOIN
			cities ct ON c.city_id = ct.id
		LEFT JOIN
			states st ON ct.state_id = st.id
		WHERE
			c.listing_type = 2
			AND c.id = :id
	`
	arg["id"] = req.Id

	if !req.WithSoftDeleted {
		query += "AND c.deleted_at IS NULL"
	}

	if req.Role != "superadmin" && req.Role != "admin" {
		// if user is not admin, then user_id is required (user role is client)
		// if client that login is not have this crowner,
		// then can't see this crowner if this crowner is not visible and not accepted
		// if client that login is have this crowner,
		// then can see this crowner even if this crowner is not visible and not accepted
		query += `
		AND (
			1 = (
				CASE
					WHEN cr.user_id = :user_id THEN 1
					WHEN cr.user_id != :user_id AND cr.acceptance_status = 2 THEN 1
					ELSE 0
				END
			)
		)`
		arg["user_id"] = req.UserId
	}

	nstmt, err := c.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailCommunity failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.GetContext(ctx, &res, arg)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repository::crownerRepo-DetailCommunity community not found")
			return res, errmsg.NewHttpErrors(404, "id", "community not found.")
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailCommunity failed to get named context")
		return res, err
	}

	query = `
		SELECT
			t.id,
			t.title
		FROM
			crowners_tags ct
		LEFT JOIN
			tags t ON ct.tag_id = t.id
		WHERE
			ct.crowner_id = $1
	`

	err = c.db.SelectContext(ctx, &res.Tags, query, res.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailCommunity failed to select context")
		return res, err
	}

	return res, nil
}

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
