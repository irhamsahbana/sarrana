package repository

import (
	"codebase-app/internal/module/crowner/dto"
	"context"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (c *crownerRepo) ToggleInterest(ctx context.Context, req *dto.ToggleInterestRequest) (bool, error) {
	type userInterestCheck struct {
		IsInterested bool       `db:"is_interested"`
		DeletedAt    *time.Time `db:"deleted_at"`
	}

	var (
		isInterested = false
		check        userInterestCheck
	)

	tx, err := c.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to begin transaction")
		return isInterested, err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to rollback transaction")
			}
		}
	}()

	queryLock := `SELECT 1 FROM crowners WHERE id = $1 FOR UPDATE` // to lock the row, so no other transaction can update it
	_, err = tx.ExecContext(ctx, queryLock, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to exec context")
		return isInterested, err
	}

	queryCheck := `
		SELECT
			EXISTS(SELECT 1 FROM crowners_users_interests WHERE crowner_id = $1 AND user_id = $2) AS is_interested,
			deleted_at
		FROM
			crowners
		WHERE
			id = $1
	`
	err = tx.GetContext(ctx, &check, queryCheck, req.Id, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to get context")
		return isInterested, err
	}

	if check.DeletedAt == nil && check.IsInterested { // if interested and not deleted
		queryDelete := `DELETE FROM crowners_users_interests WHERE crowner_id = $1 AND user_id = $2`
		_, err = tx.ExecContext(ctx, queryDelete, req.Id, req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to exec context")
			return isInterested, err
		}

		// decrement interest count
		queryDecrement := `UPDATE crowners SET interest_counter = interest_counter - 1 WHERE id = $1 AND DELETED_AT IS NULL AND interest_counter > 0`
		_, err = tx.ExecContext(ctx, queryDecrement, req.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to exec context")
			return isInterested, err
		}
	} else if check.DeletedAt == nil && !check.IsInterested { // if not interested and not deleted
		queryInsert := `INSERT INTO crowners_users_interests (id, crowner_id, user_id) VALUES ($1, $2, $3)`
		_, err = tx.ExecContext(ctx, queryInsert, ulid.Make().String(), req.Id, req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to exec context")
			return isInterested, err
		}

		// increment interest count
		queryIncrement := `UPDATE crowners SET interest_counter = interest_counter + 1 WHERE id = $1 AND DELETED_AT IS NULL`
		_, err = tx.ExecContext(ctx, queryIncrement, req.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to exec context")
			return isInterested, err
		}
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-ToggleInterest failed to commit transaction")
		return isInterested, err
	}

	return !check.IsInterested, nil
}
