package repository

import (
	"codebase-app/internal/module/user/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *userRepo) UpdatePhoneVerication(ctx context.Context, req *entity.VerifyPhoneReq) error {
	query := `
		UPDATE businesses
		SET phone_number_verified_at = NOW()
		WHERE user_id = ? AND deleted_at IS NULL
	`
	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdatePhoneVerication - failed to update phone verification")
		return err
	}

	return nil
}
