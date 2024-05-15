package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (r *MemberManagementRepository) FindMemberDetail(ctx context.Context, req *dto.MemberDetailRequest) (*domain.User, error) {
	var (
		user = &domain.User{}
	)

	query := `
		SELECT
			ulid,
			first_name,
			last_name,
			email,
			subscribe_newsletter
		FROM
			users
		WHERE
			ulid = $1 AND
			deleted_at IS NULL
	`

	if req.WithSoftDelete {
		query = `
			SELECT
				ulid, first_name, last_name, email, subscribe_newsletter
			FROM
				users
			WHERE
				ulid = $1
		`
	}

	err := r.db.GetContext(ctx, user, query, req.Ulid)
	if err != nil {
		if err == sql.ErrNoRows {
			msg := "member not found or has been deleted."
			if req.WithSoftDelete {
				msg = "member not found."
			}
			return nil, errmsg.NewHttpErrors(http.StatusNotFound, "ulid", msg)
		}
		log.Error().Err(err).Msg("repository::MemberManagementRepository-FindMemberDetail failed to get user")
		return nil, err
	}

	return user, nil
}
