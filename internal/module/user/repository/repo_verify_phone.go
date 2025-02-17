package repository

import (
	"codebase-app/internal/module/user/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *userRepo) UpdatePhoneVerication(ctx context.Context, req *entity.VerifyPhoneReq) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdatePhoneVerication - failed to begin transaction")
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE businesses
		SET phone_number_verified_at = NOW()
		WHERE user_id = ? AND deleted_at IS NULL
	`
	_, err = tx.ExecContext(ctx, tx.Rebind(query), req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdatePhoneVerication - failed to update phone verification")
		return err
	}

	type business struct {
		Id         string `db:"id"`
		IsPersonal bool   `db:"is_personal"`
	}
	var b business
	query = `
		SELECT
			id,
			CASE
				WHEN license_url IS NULL THEN TRUE
				ELSE FALSE
			END AS is_personal
		FROM businesses
		WHERE user_id = ? AND deleted_at IS NULL
		FOR UPDATE
	`

	err = tx.GetContext(ctx, &b, tx.Rebind(query), req.UserId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::UpdatePhoneVerication - business not found")
			return errmsg.NewHttpErrors(404).Message("Business not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdatePhoneVerication - failed to get business id")
		return err
	}

	if b.IsPersonal {
		// check for registration reward
		var alreadyGetReward bool
		query = `
			SELECT EXISTS(
				SELECT 1
				FROM business_rewards
				WHERE business_id = ?
				AND code = 'registration_rewards'
			)
		`

		err = tx.GetContext(ctx, &alreadyGetReward, tx.Rebind(query), b.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdatePhoneVerication - failed to check registration reward")
			return err
		}

		if !alreadyGetReward {
			query = `
				INSERT INTO business_rewards (id, business_id, code, credits)
				VALUES (?, ?, 'registration_rewards', 100)
			`

			_, err = tx.ExecContext(ctx, tx.Rebind(query), ulid.Make().String(), b.Id)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::UpdatePhoneVerication - failed to insert registration reward")
				return err
			}

			// update business credits
			query = `
				UPDATE businesses
				SET credits = COALESCE(credits, 0) + 100
				WHERE id = ?
				AND deleted_at IS NULL
			`

			_, err = tx.ExecContext(ctx, tx.Rebind(query), b.Id)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::UpdatePhoneVerication - failed to update business credits")
				return err
			}

			// insert business credits log
			query = `
				INSERT INTO business_credits_logs (business_id, credits, notes)
				VALUES (?, 100, 'registration_rewards')
			`

			_, err = tx.ExecContext(ctx, tx.Rebind(query), b.Id)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::UpdatePhoneVerication - failed to insert business credits log")
				return err
			}
		}
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdatePhoneVerication - failed to commit transaction")
		return err
	}

	return nil
}
