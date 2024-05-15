package pg

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *MemberManagementRepository) DeleteMember(ctx context.Context, req *dto.DeleteMemberRequest) error {
	query := `
	UPDATE
		users
	SET
		deleted_at = NOW()
	WHERE
		ulid = $1 AND deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, query, req.Ulid)
	if err != nil {
		log.Error().Err(err).Msg("repository::MemberManagementRepository-DeleteMember failed to delete user")
		return err
	}

	return nil
}
