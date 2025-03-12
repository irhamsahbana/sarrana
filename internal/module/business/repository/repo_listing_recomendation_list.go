package repository

import (
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/gosimple/slug"
	"github.com/rs/zerolog/log"
)

func (r *businessRepo) GetListingRecommendations(ctx context.Context, req *entity.GetListingRecommendationsReq) (entity.GetListingRecommendationsResp, error) {
	if req.UserId != "" {
		return r.GetListingRecommendationsForLoggedInUser(ctx, req)
	} else {
		return r.GetListingRecommendationsForGuest(ctx)
	}
}

func (r *businessRepo) GetListingRecommendationsForLoggedInUser(ctx context.Context, req *entity.GetListingRecommendationsReq) (entity.GetListingRecommendationsResp, error) {
	var (
		res entity.GetListingRecommendationsResp
	)
	res.Items = make([]entity.ListingRecommendationItem, 0)

	query := `
		WITH business_embedding AS (
			SELECT embedding
			FROM business_preferences
			WHERE business_id = (SELECT id FROM businesses WHERE user_id = ?)
		)
		SELECT
			l.id,

			CASE
				WHEN b.license_url IS NOT NULL THEN b.name
				ELSE u.username
			END AS company_name,
			b.image_url AS company_image_url,
			CASE
				WHEN b.license_url IS NOT NULL THEN true
				ELSE false
			END AS is_company,
			b.rating,
			b.total_reviews,

			l.title,
			l.price,
			l.image_url AS listing_image_url,
			l.embedding <=> (SELECT embedding FROM business_embedding) AS similarity

		FROM business_listings l
		JOIN businesses b ON l.business_id = b.id
		LEFT JOIN users u ON b.user_id = u.id
		WHERE
			l.deleted_at IS NULL
			AND l.acceptance_status = 'published'
			AND l.end_date >= NOW()
		ORDER BY
			similarity
		LIMIT 10
	`

	err := r.db.SelectContext(ctx, &res.Items, r.db.Rebind(query), req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetListingRecommendations - failed to query")
		return res, err
	}

	for i := range res.Items {
		res.Items[i].Slug = slug.Make(res.Items[i].Title)
		res.Items[i].Price = res.Items[i].Price.RoundCeil(2)
	}

	return res, nil
}

func (r *businessRepo) GetListingRecommendationsForGuest(ctx context.Context) (entity.GetListingRecommendationsResp, error) {
	var (
		res entity.GetListingRecommendationsResp
	)
	res.Items = make([]entity.ListingRecommendationItem, 0)

	query := `
		SELECT
			l.id,

			CASE
				WHEN b.license_url IS NOT NULL THEN b.name
				ELSE u.username
			END AS company_name,
			b.image_url AS company_image_url,
			CASE
				WHEN b.license_url IS NOT NULL THEN true
				ELSE false
			END AS is_company,
			b.rating,
			b.total_reviews,

			l.title,
			l.price,
			l.image_url AS listing_image_url
		FROM business_listings l
		JOIN businesses b ON l.business_id = b.id
		LEFT JOIN users u ON b.user_id = u.id
		WHERE
			l.deleted_at IS NULL
			AND l.acceptance_status = 'published'
			AND l.end_date >= NOW()
		ORDER BY
			l.click_counter DESC
		LIMIT 10
	`

	err := r.db.SelectContext(ctx, &res.Items, r.db.Rebind(query))
	if err != nil {
		log.Error().Err(err).Msg("repo::GetListingRecommendationsForGuest - failed to query")
		return res, err
	}

	for i := range res.Items {
		res.Items[i].Slug = slug.Make(res.Items[i].Title)
		res.Items[i].Price = res.Items[i].Price.RoundCeil(2)
	}

	return res, nil
}
