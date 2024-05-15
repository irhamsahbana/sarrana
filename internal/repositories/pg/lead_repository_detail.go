package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (r *LeadRepository) LeadDetail(ctx context.Context, ulid string) (*domain.Lead, *domain.User, error) {
	var lead domain.Lead
	var user domain.User
	query := `
		SELECT
			ulid,
			user_id,
			search_keyword,
			search_result,
			is_product_found
		FROM
			leads
		WHERE
			ulid = $1
	`

	err := r.db.GetContext(ctx, &lead, query, ulid)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, errmsg.NewHttpErrors(http.StatusNotFound, "ulid", "lead not found.")
		}

		log.Error().Err(err).Msg("repository::LeadRepository-LeadDetail - Error while getting lead detail")
		return nil, nil, err
	}

	query = `
		SELECT
			first_name,
			last_name,
			email
		FROM
			users
		WHERE
			id = $1
	`

	err = r.db.GetContext(ctx, &user, query, lead.UserId)
	if err != nil {
		log.Error().Err(err).Msg("repository::LeadRepository-LeadDetail - Error while getting user detail")
		return nil, nil, err
	}

	return &lead, &user, nil
}
