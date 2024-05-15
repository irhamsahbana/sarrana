package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *ProductInquiryRepository) AdminProductInquiryList(ctx context.Context, req *dto.AdminProductInquiryListRequest) ([]*domain.ProductInquiryWithProductAndUser, *dto.Meta, error) {
	var (
		pi           = make([]*domain.ProductInquiryWithProductAndUser, 0)
		meta         = &dto.Meta{}
		args         = make(map[string]interface{})
		isWhereExist bool
		sortBy       string
		sortType     string
	)

	if req.SortType == "asc" {
		sortType = "ASC"
	} else {
		sortType = "DESC"
	}

	switch req.SortBy {
	case "first_name":
		args["sort_by"] = "u.first_name"
		sortBy = "u.first_name"
	case "email":
		args["sort_by"] = "u.email"
		sortBy = "u.email"
	case "part_number":
		args["sort_by"] = "pi.part_number"
		sortBy = "pi.part_number"
	case "manufacturer":
		args["sort_by"] = "p.manufacturer"
		sortBy = "p.manufacturer"
	case "supplier":
		args["sort_by"] = "p.supplier"
		sortBy = "p.supplier"
	case "action_taken":
		args["sort_by"] = "pi.action_taken"
		sortBy = "pi.action_taken"
	case "created_at":
		args["sort_by"] = "pi.created_at"
		sortBy = "pi.created_at"
	default:
		args["sort_by"] = "pi.created_at"
		sortBy = "pi.created_at"
	}

	args["limit"] = req.Paginate
	args["offset"] = (req.Page - 1) * req.Paginate

	query := `
		SELECT
			COUNT(*) OVER() AS total,
			pi.ulid AS ulid,
			pi.user_id AS user_id,
			p.ulid AS product_ulid,
			u.first_name AS first_name,
			u.last_name AS last_name,
			u.email AS email,
			pi.part_number AS part_number,
			p.manufacturer AS manufacturer,
			p.supplier AS supplier,
			pi.action_taken AS action_taken,
			pi.country AS country,
			pi.created_at AS created_at
		FROM
			product_inquiries pi
		LEFT JOIN
			products p ON pi.product_ulid = p.ulid
		LEFT JOIN
			users u ON pi.user_id = u.id
		`

	if req.ActionTaken != "all" {
		query += " WHERE pi.action_taken = :action_taken"
		args["action_taken"] = req.ActionTaken == "true"
		isWhereExist = true
	}

	if req.Email != "" {
		if isWhereExist { // use ilike query for case insensitive
			query += " AND u.email ILIKE :email"
		} else {
			query += " WHERE u.email ILIKE :email"
		}
		args["email"] = "%" + req.Email + "%"
		isWhereExist = true
	}

	if req.PartNumber != "" {
		if isWhereExist {
			query += " AND p.part_number ILIKE :part_number"
		} else {
			query += " WHERE p.part_number ILIKE :part_number"
		}
		args["part_number"] = "%" + req.PartNumber + "%"
		isWhereExist = true
	}

	if req.Manufacturer != "" {
		if isWhereExist {
			query += " AND p.manufacturer ILIKE :manufacturer"
		} else {
			query += " WHERE p.manufacturer ILIKE :manufacturer"
		}
		args["manufacturer"] = "%" + req.Manufacturer + "%"
		isWhereExist = true
	}

	if req.Supplier != "" {
		if isWhereExist {
			query += " AND p.supplier ILIKE :supplier"
		} else {
			query += " WHERE p.supplier ILIKE :supplier"
		}
		args["supplier"] = "%" + req.Supplier + "%"
		isWhereExist = true
	}

	if req.Country != "" {
		if isWhereExist {
			query += " AND pi.country = :country"
		} else {
			query += " WHERE pi.country = :country"
		}
		args["country"] = req.Country
		isWhereExist = true
	}

	if req.Name != "" {
		if isWhereExist {
			query += " AND (u.first_name ILIKE :name OR u.last_name ILIKE :name)"
		} else {
			query += " WHERE (u.first_name ILIKE :name OR u.last_name ILIKE :name)"
		}
		args["name"] = "%" + req.Name + "%"
		// isWhereExist = true
	}

	query += " ORDER BY " + sortBy + " " + sortType + " LIMIT :limit OFFSET :offset"

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductInquiryRepository-AdminProductInquiryList unable to prepare named context")
		return nil, nil, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &pi, args)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductInquiryRepository-AdminProductInquiryList unable to select context")
		return nil, nil, err
	}

	if len(pi) > 0 {
		meta.TotalData = pi[0].Total
	}
	meta.Paginate = req.Paginate
	meta.Page = req.Page
	meta.TotalPage = dto.TotalPage(meta.TotalData, req.Paginate)

	return pi, meta, nil
}
