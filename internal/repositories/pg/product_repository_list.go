package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	pkg "codebase-app/pkg"
	"context"
	"encoding/json"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *ProductRepository) FindAllList(ctx context.Context, req *dto.ProductListRequest) ([]*domain.Product, *dto.Meta, error) {
	type (
		selectedProduct struct {
			Total int64 `db:"total"`
			domain.Product
		}
	)

	var (
		products         = make([]*domain.Product, 0)
		selectedProducts = make([]*selectedProduct, 0)
		args             = make(map[string]interface{}, 0)
		meta             = &dto.Meta{}
		offset           = (req.Page - 1) * req.Paginate
		limit            = req.Paginate
	)

	query := `
	SELECT
		COUNT(*) OVER() AS total,
		slug_product,
		slug_part_number,
		part_number,
		manufacturer,
		description,
		available_quantity
	FROM
		products
	WHERE
		deleted_at IS NULL
	`

	args["offset"] = offset
	args["limit"] = limit

	if req.Keyword != "" {
		query += ` AND keyword_tsvector @@ to_tsquery('english', :keyword)`
		formattedKeywords := pkg.FormatKeywords(req.Keyword)
		args["keyword"] = formattedKeywords
	}

	query += `ORDER BY ` + req.SortBy + ` ` + req.SortType + ` OFFSET :offset LIMIT :limit`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-FindAllList - Error while preparing query")
		return nil, meta, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &selectedProducts, args)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-FindAllList - Error while getting products")
		return nil, meta, err
	}

	if len(selectedProducts) > 0 {
		meta.TotalData = selectedProducts[0].Total
	}
	meta.Page = req.Page
	meta.Paginate = req.Paginate
	meta.TotalPage = meta.CountTotalPage()

	for _, selectedProduct := range selectedProducts {
		products = append(products, &selectedProduct.Product)
	}

	processLead(ctx, meta, products, req, r)

	return products, meta, nil
}

func processLead(ctx context.Context, meta *dto.Meta, products []*domain.Product, req *dto.ProductListRequest, r *ProductRepository) {
	userInfo, ok := ctx.Value("user_info").(map[string]interface{})
	if !ok {
		log.Error().Msg("repository::ProductRepository-FindAllList - User info not found")
	}
	if ok {
		userId, userOk := userInfo["user_id"].(int64)
		if !userOk {
			log.Error().Msg("repository::ProductRepository-FindAllList - User Id not found")
		}
		isVerified, isVerifiedOk := userInfo["is_verified"].(bool)
		if !isVerifiedOk {
			log.Error().Msg("repository::ProductRepository-FindAllList - User verification status not found")
		}

		if isVerified && userId > 0 && userOk && isVerifiedOk && meta.Page == 1 {
			log.Info().Msg("repository::ProductRepository-FindAllList - Generating lead for user ...")

			query := `
			INSERT INTO leads
				(ulid, user_id, search_keyword, search_result, is_product_found)
			VALUES
				($1, $2, $3, $4, $5)
			`

			// product json encode and save to db as string
			searchResult := struct {
				Items []*domain.Product `json:"items"`
				Meta  *dto.Meta         `json:"meta"`
			}{
				Items: products,
				Meta:  meta,
			}

			res, err := json.Marshal(searchResult)
			if err != nil {
				log.Error().Err(err).Msg("repository::ProductRepository-FindAllList - Error while encoding product json")
			}

			var isFound bool
			if len(products) > 0 {
				isFound = true
			}

			_, err = r.db.Exec(query, ulid.Make().String(), userId, req.Keyword, string(res), isFound)
			if err != nil {
				log.Error().Err(err).Msg("repository::ProductRepository-FindAllList - Error while saving search history")
			}
		}
	}
}
