package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *LeadRepository) LeadList(ctx context.Context, req *dto.LeadListRequest) ([]*domain.LeadWithUser, *dto.Meta, error) {
	var (
		leads      = make([]*domain.LeadWithUser, 0)
		query      string
		limit      = req.Paginate
		offset     = (req.Page - 1) * req.Paginate
		args       = make(map[string]interface{}, 0)
		whereExist bool
	)

	args["limit"] = limit
	args["offset"] = offset
	args["sort_type"] = req.SortType

	switch {
	case req.SortBy == "search_result":
		args["sort_by"] = "l.is_product_found"
	case req.SortBy == "search_keyword":
		args["sort_by"] = "l.search_keyword"
	case req.SortBy == "user_name":
		args["sort_by"] = "u.first_name"
	case req.SortBy == "user_email":
		args["sort_by"] = "u.email"
	default:
		args["sort_by"] = "l.created_at"
	}

	query = `
		SELECT
			count(*) OVER() AS total,
			l.ulid,
			l.search_keyword,
			l.is_product_found,
			l.user_id,
			u.first_name,
			u.last_name,
			u.email
		FROM
			leads l
		LEFT JOIN users u ON l.user_id = u.id
	`

	if req.SearchKeyword != nil {
		query += ` WHERE l.search_keyword ILIKE :search_keyword `
		args["search_keyword"] = "%" + *req.SearchKeyword + "%"
		whereExist = true
	}

	if req.SearchResult != "all" {
		if whereExist {
			query += ` AND `
		} else {
			query += ` WHERE `
		}

		query += `l.is_product_found = :search_result `
		args["search_result"] = req.SearchResult == "true"

		whereExist = true
	}

	if req.UserName != nil {
		if whereExist {
			query += ` AND `
		} else {
			query += ` WHERE `
		}

		query += `u.first_name = :user_name `
		args["user_name"] = *req.UserName
		whereExist = true
	}

	if req.UserEmail != nil {
		if whereExist {
			query += ` AND `
		} else {
			query += ` WHERE `
		}

		query += `u.email = :user_email `
		args["user_email"] = *req.UserEmail
	}

	query += ` ORDER BY ` + args["sort_by"].(string) + ` ` + args["sort_type"].(string) + ` LIMIT :limit OFFSET :offset `

	rows, err := r.db.NamedQueryContext(ctx, query, args)
	if err != nil {
		log.Error().Err(err).Msg("repository::LeadRepository-LeadList - Error while getting leads")
		return nil, nil, err
	}

	for rows.Next() {
		var lead domain.LeadWithUser
		err := rows.StructScan(&lead)
		if err != nil {
			log.Error().Err(err).Msg("repository::LeadRepository-LeadList - Error while scanning leads")
			return nil, nil, err
		}

		leads = append(leads, &lead)
	}

	var totalData int64
	if len(leads) > 0 {
		totalData = leads[0].Total
	}

	meta := dto.Meta{
		TotalData: totalData,
		Paginate:  req.Paginate,
		Page:      req.Page,
		TotalPage: dto.TotalPage(totalData, req.Paginate),
	}

	return leads, &meta, nil
}
