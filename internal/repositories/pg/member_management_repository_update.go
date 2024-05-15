package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
	"time"

	"github.com/rs/zerolog/log"
)

func (r *MemberManagementRepository) UpdateMember(ctx context.Context, req *dto.UpdateMemberRequest) (*domain.User, error) {
	var (
		now  = time.Now().UTC()
		user = &domain.User{
			Ulid:                req.Ulid,
			FirstName:           req.FirstName,
			LastName:            req.LastName,
			Email:               req.Email,
			SubscribeNewsletter: req.SubscribeNewsletter,
			UpdatedAt:           now,
		}
	)

	query := `
		UPDATE
			users
		SET
			first_name = :first_name,
			last_name = :last_name,
			email = :email,
			subscribe_newsletter = :subscribe_newsletter,
			updated_at = :updated_at
		WHERE
			ulid = :ulid
	`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::MemberManagementRepository-UpdateMember failed to prepare named query")
		return nil, err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, user)
	if err != nil {
		log.Error().Err(err).Msg("repository::MemberManagementRepository-UpdateMember failed to update user")
		return nil, err
	}

	return user, nil
}
