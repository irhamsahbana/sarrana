package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (r *AuthRepository) FindById(ctx context.Context, id int64) (*domain.User, error) {
	var (
		users = &domain.User{}
	)

	err := r.db.GetContext(ctx, users, "SELECT * FROM users WHERE id = $1", id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Error().Err(err).Msg("repository::FindById - User not found")
			return nil, errmsg.NewHttpErrors(http.StatusNotFound, "user_id", "user not found.")
		}

		log.Error().Err(err).Msg("repository::FindById - Error while getting user by id")
		return nil, err
	}
	return users, nil
}
