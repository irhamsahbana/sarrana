package repository

import (
	"codebase-app/internal/module/crowner/domain"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

func (c *crownerRepo) ListPublicCrownerTags(ctx context.Context, crownerIds []string) (map[string][]domain.CrownerResultTag, error) {
	type (
		dao struct {
			CrownerId string `db:"crowner_id"`
			TagId     string `db:"id"`
			TagName   string `db:"title"`
		}
	)

	var (
		res  = make(map[string][]domain.CrownerResultTag)
		data = make([]dao, 0)
	)

	query := `
		SELECT
			ct.crowner_id,
			t.id,
			t.title
		FROM
			crowners_tags ct
		LEFT JOIN
			tags t ON t.id = ct.tag_id
		WHERE
			ct.crowner_id IN (?)
	`
	query, args, err := sqlx.In(query, crownerIds)
	if err != nil {
		log.Error().Err(err).Any("payload", crownerIds).Msg("repository::crownerRepo-ListPublicEventTags failed to sqlx in")
		return res, err
	}

	query = c.db.Rebind(query)

	err = c.db.SelectContext(ctx, &data, query, args...)
	if err != nil {
		log.Error().Err(err).Any("payload", crownerIds).Msg("repository::crownerRepo-ListPublicEventTags failed to select context")
		return res, err
	}

	for _, d := range data {
		res[d.CrownerId] = append(res[d.CrownerId], domain.CrownerResultTag{
			CrownerId: d.CrownerId,
			TagResult: domain.TagResult{
				Id:    d.TagId,
				Title: d.TagName,
			},
		})
	}

	return res, nil
}
