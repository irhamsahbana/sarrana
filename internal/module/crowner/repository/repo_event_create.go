package repository

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"
	"time"

	"github.com/gosimple/slug"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) CreateEvent(ctx context.Context, req *dto.CreateEventRequest) (domain.CreateEventResult, error) {
	var (
		err            error
		res            domain.CreateEventResult
		crownerId      = ulid.Make().String()
		crownerEventId = ulid.Make().String()
		crowner        domain.Crowner
		crownerEvent   domain.CrownerEventListing
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repo::CreateEvent - failed to begin transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Msg("repo::CreateEvent - rolling back transaction")
			if err := tx.Rollback(); err != nil {
				log.Error().Err(err).Msg("repo::CreateEvent - failed to rollback transaction")
			}
		} else {
			err = tx.Commit()
			if err != nil {
				log.Error().Err(err).Msg("repo::CreateEvent - failed to commit transaction")
			}
		}
	}()

	query := `
		INSERT INTO crowners (
			id, city_id, user_id, listing_type, title, slug, address, latitude, longitude, about, acceptance_status, is_visible, image_url, image_filename
		) VALUES (
			:id, :city_id, :user_id, :listing_type, :title, :slug, :address, :latitude, :longitude, :about, :acceptance_status, :is_visible, :image_url, :image_filename
		) RETURNING
		 id, city_id, user_id, listing_type, title, slug, address, latitude, longitude, about, acceptance_status, is_visible, image_url, image_filename
	`

	crowner.Id = crownerId
	crowner.CityId = req.CityId
	crowner.UserId = req.UserId
	crowner.ListingType = domain.ListingTypeEvent
	crowner.Title = req.Title
	crowner.Slug = slug.Make(req.Title)
	crowner.Address = req.Address
	crowner.Lat = req.Lat
	crowner.Long = req.Long
	crowner.About = req.About
	crowner.AcceptanceStat = domain.AcceptanceStatusIdle
	crowner.IsVisible = false
	crowner.ImgUrl = req.ImgUrl
	crowner.ImgFilename = req.ImgFilename

	nstmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateEvent - failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.QueryRowxContext(ctx, crowner).StructScan(&crowner)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateEvent - failed to execute named context")
		return res, err
	}

	query = `
		INSERT INTO crowners_event_listings (
			id, crowner_id, user_id, community_id, timezone_id, date_time, price
		) VALUES (
			:id, :crowner_id, :user_id, :community_id, :timezone_id, :date_time, :price
		) RETURNING *
	`

	parsedDatetime, err := time.Parse(time.DateTime, req.Datetime)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateEvent - failed to parse datetime")
		return res, err
	}
	crownerEvent.Id = crownerEventId
	crownerEvent.CrownerId = crownerId
	crownerEvent.UserId = req.UserId
	crownerEvent.CommunityId = req.CommunityId
	crownerEvent.TimezoneId = req.TimezoneId
	crownerEvent.Datetime = parsedDatetime
	crownerEvent.Price = req.Price

	nstmt2, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateEvent - failed to prepare named context")
		return res, err
	}
	defer nstmt2.Close()

	err = nstmt2.QueryRowxContext(ctx, crownerEvent).StructScan(&crownerEvent)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateEvent - failed to execute named context")
		return res, err
	}

	// bulk insert tags
	if len(req.Tags) > 0 {
		query = `
			INSERT INTO crowners_tags (id, crowner_id, tag_id) VALUES (:id, :crowner_id, :tag_id)
		`

		tagMaps := make([]map[string]any, 0)
		for _, tagId := range req.Tags {
			tagMaps = append(tagMaps, map[string]any{
				"id":         ulid.Make().String(),
				"crowner_id": crownerId,
				"tag_id":     tagId,
			})
		}

		_, err = tx.NamedExecContext(ctx, query, tagMaps)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateEvent - failed to bulk insert tags")
			return res, err
		}
	}

	res.Crowner = crowner
	res.Detail = crownerEvent

	// reserved the event to crowners_event_rsvps table
	query = `
		INSERT INTO crowners_event_rsvps
			(id, user_id, crowner_id)
		VALUES
			(:id, :user_id, :crowner_id)
	`
	values := map[string]any{
		"id":         ulid.Make().String(),
		"user_id":    req.UserId,
		"crowner_id": crownerId,
	}
	_, err = tx.NamedExecContext(ctx, query, values)

	return res, nil
}
