package repository

import (
	"codebase-app/internal/infrastructure/config"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (c *crownerRepo) ToggleEventRsvp(ctx context.Context, req *dto.ToggleEventRsvpRequest) (dto.ToggleEventRsvpResult, error) {
	type userRsvpCheck struct {
		CrownerId string     `db:"crowner_id"`
		UserId    string     `db:"user_id"`
		IsRsvp    bool       `db:"is_rsvp"`
		IsEvent   bool       `db:"is_event"`
		DeletedAt *time.Time `db:"deleted_at"`
	}

	var (
		check  userRsvpCheck
		result dto.ToggleEventRsvpResult
		envFE  = config.Envs.FrontendURL
	)

	tx, err := c.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::ToggleEventRsvp failed to begin transaction")
		return result, err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::ToggleEventRsvp failed to rollback transaction")
			}
		} else {
			err = tx.Commit()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repository::ToggleEventRsvp failed to commit transaction")
			}
		}
	}()

	queryLock := `SELECT 1 FROM crowners_event_listings WHERE crowner_id = $1 FOR UPDATE` // to lock the row, so no other transaction can update it
	_, err = tx.ExecContext(ctx, queryLock, req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::ToggleEventRsvp failed to exec context")
		return result, err
	}

	queryCheck := `
		SELECT
			id AS crowner_id,
			user_id,
			EXISTS(
				SELECT 1
				FROM
					crowners_event_rsvps cer
				LEFT JOIN
					crowners c ON c.id = cer.crowner_id
				WHERE
					c.id = $1 AND cer.user_id = $2
			) AS is_rsvp,
			CASE
				WHEN listing_type = 1 THEN TRUE
				ELSE FALSE
			END AS is_event,
			deleted_at
		FROM
			crowners
		WHERE
			id = $1
	`
	err = tx.GetContext(ctx, &check, queryCheck, req.Id, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::ToggleEventRsvp failed to get context")
		return result, err
	}

	if !check.IsEvent {
		err = errmsg.NewHttpErrors(400, errmsg.WithMessage("This is not an event"))
		return result, err
	}

	if check.DeletedAt == nil && check.IsRsvp { // if rsvp and not deleted
		queryDelete := `DELETE FROM crowners_event_rsvps WHERE crowner_id = $1 AND user_id = $2`
		_, err = tx.ExecContext(ctx, queryDelete, req.Id, req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::ToggleEventRsvp failed to exec context")
			return result, err
		}

		// decrement rsvp count
		queryDecrement := `UPDATE crowners_event_listings SET rsvp_counter = rsvp_counter - 1 WHERE crowner_id = $1 AND rsvp_counter > 0`
		_, err = tx.ExecContext(ctx, queryDecrement, req.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::ToggleEventRsvp failed to exec context")
			return result, err
		}

	} else if check.DeletedAt == nil && !check.IsRsvp { // if not rsvp and not deleted
		queryInsert := `INSERT INTO crowners_event_rsvps (id, crowner_id, user_id) VALUES ($1, $2, $3)`
		_, err = tx.ExecContext(ctx, queryInsert, ulid.Make().String(), req.Id, req.UserId)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::ToggleEventRsvp failed to exec context")
			return result, err
		}

		// increment rsvp count
		queryIncrement := `UPDATE crowners_event_listings SET rsvp_counter = rsvp_counter + 1 WHERE crowner_id = $1`
		_, err = tx.ExecContext(ctx, queryIncrement, req.Id)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::ToggleEventRsvp failed to exec context")
			return result, err
		}
	}

	if !check.IsRsvp { // save notification when user rsvp to the event
		queryInsertNotification := `
			INSERT INTO notifications (
				id,
				notifier_user_id,
				notified_user_id,
				entity_type,
				entity_id,
				title,
				message,
				link
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`

		notificationId := ulid.Make().String()
		link := envFE.ClientBaseURL + envFE.CrownerEventDetail + req.Id
		_, err = tx.ExecContext(ctx, tx.Rebind(queryInsertNotification),
			notificationId,
			req.UserId,
			check.UserId,
			"crowners",
			req.Id,
			"New Reservation",
			"is reserved to your event",
			link,
		)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::ToggleEventRsvp failed to exec context")
			return result, err
		}

		result.NotificationId = notificationId
	}

	result.IsRsvp = !check.IsRsvp

	return result, nil
}
