package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (r *AuthRepository) FindByEmail(ctx context.Context, email string) (*domain.User, *domain.Company, error) {
	var user domain.User
	var company domain.Company

	err := r.db.GetContext(ctx, &user, "SELECT * FROM users WHERE email = $1", email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, errmsg.NewHttpErrors(http.StatusNotFound, "email", "user not found.")
		}

		log.Error().Err(err).Msg("repository::FindByEmail - Error while getting user by email")
		return nil, nil, err
	}

	err = r.db.GetContext(ctx, &company, "SELECT * FROM companies WHERE user_id = $1", user.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, errmsg.NewHttpErrors(http.StatusNotFound, "user_id", "company not found.")
		}

		log.Error().Err(err).Msg("repository::FindByEmail - Error while getting company by user_id")
		return nil, nil, err
	}

	return &user, &company, nil
}
