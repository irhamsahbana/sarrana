package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg"
	"context"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *MemberManagementRepository) CreateMember(ctx context.Context, req *dto.CreateMemberRequest) (*domain.User, error) {
	var (
		ulidId   = ulid.Make().String()
		password = pkg.GeneratePassword(8)
		now      = time.Now().UTC()
		user     = &domain.User{
			Ulid:                ulidId,
			FirstName:           req.FirstName,
			LastName:            req.LastName,
			Email:               req.Email,
			SubscribeNewsletter: req.SubscribeNewsletter,
			CreatedAt:           now,
			UpdatedAt:           now,
			EmailVerifiedAt:     &now,
		}
	)

	hashedPassword, err := pkg.HashPassword(password)
	if err != nil {
		log.Error().Err(err).Msg("repository::MemberManagementRepository-CreateMember failed to hash password")
		return nil, err
	}

	user.Password = hashedPassword

	query := `
		INSERT INTO
			users
			(ulid, role_id, first_name, last_name, email, password, subscribe_newsletter, created_at, updated_at, email_verified_at, is_created_by_admin)
		VALUES
			(:ulid, (SELECT id FROM roles WHERE name = 'client' LIMIT 1), :first_name, :last_name, :email, :password, :subscribe_newsletter, :created_at, :updated_at, :email_verified_at, true)
	`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::MemberManagementRepository-CreateMember failed to prepare named query")
		return nil, err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, user)
	if err != nil {
		log.Error().Err(err).Msg("repository::MemberManagementRepository-CreateMember failed to insert user")
		return nil, err
	}

	return user, nil
}
