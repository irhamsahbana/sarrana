package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/ports"

	"codebase-app/internal/module/crowner/dto"
	"context"

	"codebase-app/internal/module/crowner/domain"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type crownerRepo struct {
	db      *sqlx.DB
	storage *s3.Client
}

func NewCrownerRepo() ports.CrownerRepository {
	return &crownerRepo{
		db:      adapter.Adapters.CrownersPostgres,
		storage: adapter.Adapters.CrownersStorage,
	}
}

func (r *crownerRepo) UpdateVisibility(ctx context.Context, req *dto.UpdateVisibilityRequest) error {
	var (
		arg = make(map[string]any)
	)

	query := `
		UPDATE
			crowners
		SET
			is_visible = :is_visible,
			updated_at = NOW()
		WHERE
			id = :id
			AND deleted_at IS NULL
	`
	arg["id"] = req.EventId
	arg["is_visible"] = req.Visibility

	if req.Role != "superadmin" && req.Role != "admin" {
		query += "AND user_id = :user_id"
		arg["user_id"] = req.UserId
	}

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateVisibility failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateVisibility failed to execute named context")
		return err
	}

	return nil
}

func (r *crownerRepo) CreateCommunityTutor(ctx context.Context, req *dto.CreateCommunityTutorRequest) error {
	panic("TODO: Implement")
}

func (r *crownerRepo) UpdateCommunityTutor(ctx context.Context, req *dto.UpdateCommunityTutorRequest) error {
	panic("TODO: Implement")
}

func (r *crownerRepo) DeleteCommunityTutor(ctx context.Context, req *dto.DeleteCommunityTutorRequest) error {
	panic("TODO: Implement")
}

func (r *crownerRepo) DetailCommunityTutor(ctx context.Context, req *dto.DetailCommunityTutorRequest) (domain.DetailCommunityTutorResult, error) {
	panic("TODO: Implement")
}

func (r *crownerRepo) ListCommunityTutors(ctx context.Context, req *dto.ListCommunityTutorRequest) (domain.CommunityTutorsResult, error) {
	panic("TODO: Implement")
}

func (r *crownerRepo) ListCommunityTutorInterests(ctx context.Context, req *dto.ListCommunityTutorInterestsRequest) (domain.InterestResult, error) {
	panic("TODO: Implement")
}
