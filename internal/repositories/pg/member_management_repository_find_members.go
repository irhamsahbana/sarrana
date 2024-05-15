package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *MemberManagementRepository) FindMembers(ctx context.Context, req *dto.MemberListRequest) ([]*domain.User, *dto.Meta, error) {
	type (
		selectedUser struct {
			Total int64 `db:"total"`
			domain.User
		}
	)

	var (
		selectedUsers = make([]*selectedUser, 0)
		users         = make([]*domain.User, 0)
		meta          = &dto.Meta{}
		args          = make(map[string]interface{})
		sortBy        string
		sortType      string
	)

	if req.SortType == "asc" {
		sortType = "ASC"
	} else {
		sortType = "DESC"
	}

	switch req.SortBy {
	case "first_name":
		args["sort_by"] = "first_name"
		sortBy = "first_name"
	case "last_name":
		args["sort_by"] = "last_name"
		sortBy = "last_name"
	case "email":
		args["sort_by"] = "email"
		sortBy = "email"
	case "subscribe_newsletter":
		args["sort_by"] = "subscribe_newsletter"
		sortBy = "subscribe_newsletter"
	default:
		args["sort_by"] = "email_verified_at"
		sortBy = "email_verified_at"
	}

	args["limit"] = req.Paginate
	args["offset"] = (req.Page - 1) * req.Paginate

	query := `
		SELECT
			COUNT(*) OVER() AS total,
			ulid,
			first_name,
			last_name,
			email,
			subscribe_newsletter
		FROM
			users
		WHERE
			email_verified_at IS NOT NULL AND
			deleted_at IS NULL AND
			role_id <> (SELECT id FROM roles WHERE name = 'admin' LIMIT 1)
	`

	if req.WithSoftDelete {
		query = `
		SELECT
			COUNT(*) OVER() AS total,
			ulid,
			first_name,
			last_name,
			email,
			subscribe_newsletter
		FROM
			users
		WHERE
			email_verified_at IS NOT NULL AND
			role_id <> (SELECT id FROM roles WHERE name = 'admin' LIMIT 1)
		`
	}

	if req.SubscribeNewsletter != "all" {
		query += " AND subscribe_newsletter = :subscribe_newsletter"
		args["subscribe_newsletter"] = req.SubscribeNewsletter
	}

	if req.Email != "" {
		query += " AND email ILIKE :email"
		args["email"] = "%" + req.Email + "%"
	}

	if req.Name != "" {
		query += " AND (first_name ILIKE :name OR last_name ILIKE :name)"
		args["name"] = "%" + req.Name + "%"
	}

	query += " ORDER BY " + sortBy + " " + sortType + " LIMIT :limit OFFSET :offset"

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::MemberManagementRepository-FindMembers failed to prepare named query")
		return nil, nil, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &selectedUsers, args)
	if err != nil {
		log.Error().Err(err).Msg("repository::MemberManagementRepository-FindMembers failed to select")
		return nil, nil, err
	}

	meta.Paginate = req.Paginate
	meta.Page = req.Page
	if len(selectedUsers) > 0 {
		meta.TotalData = selectedUsers[0].Total
	}
	meta.TotalPage = meta.CountTotalPage()

	for _, selectedUser := range selectedUsers {
		users = append(users, &selectedUser.User)
	}

	return users, meta, nil
}
