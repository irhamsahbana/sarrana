package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/crowner/ports"
	"time"

	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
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

func (r *crownerRepo) CreatePubEvent(ctx context.Context, req *dto.CreatePubEventRequest) (domain.CreatePubEventResult, error) {
	var (
		res            domain.CreatePubEventResult
		crownerId      = ulid.Make().String()
		crownerEventId = ulid.Make().String()
		crowner        domain.Crowner
		crownerEvent   domain.CrownerEventListing
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repository::crownerRepo-CreatePubEvent failed to begin transaction")
		return res, err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO crowners (
			id, city_id, user_id, listing_type, title, address, latitude, longitude, about, acceptance_status, is_visible, image_url, image_filename
		) VALUES (
			:id, :city_id, :user_id, :listing_type, :title, :address, :latitude, :longitude, :about, :acceptance_status, :is_visible, :image_url, :image_filename
		) RETURNING *
	`

	crowner.Id = crownerId
	crowner.CityId = req.CityId
	crowner.UserId = req.UserId
	crowner.ListingType = domain.ListingTypeEvent
	crowner.Title = req.Title
	crowner.Address = req.Address
	crowner.Lat = req.Lat
	crowner.Long = req.Long
	crowner.About = req.About
	crowner.AcceptanceStat = domain.AcceptanceStatusIdle
	crowner.IsVisible = true
	crowner.ImgUrl = req.ImgUrl
	crowner.ImgFilename = req.ImgFilename

	nstmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.QueryRowxContext(ctx, crowner).StructScan(&crowner)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to execute named context")
		return res, err
	}

	query = `
		INSERT INTO crowners_event_listings (
			id, crowner_id, user_id, community_id, timezone_id, date_time, price
		) VALUES (
			:id, :crowner_id, :user_id, :community_id, :timezone_id, :date_time, :price
		) RETURNING *
	`

	layout := "2006-01-02T15:04:05Z" // Adjust the layout according to your datetime format
	parsedDatetime, err := time.Parse(layout, req.Datetime)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to parse datetime")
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
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to prepare named context")
		return res, err
	}
	defer nstmt2.Close()

	err = nstmt2.QueryRowxContext(ctx, crownerEvent).StructScan(&crownerEvent)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to execute named context")
		return res, err
	}

	// bulk insert tags
	if len(req.Tags) > 0 {
		query = `
			INSERT INTO crowners_tags (id, crowner_id, tag_id) VALUES (:id, :crowner_id, :tag_id)
		`

		tagMaps := make([]map[string]interface{}, 0)
		for _, tagId := range req.Tags {
			tagMaps = append(tagMaps, map[string]any{
				"id":         ulid.Make().String(),
				"crowner_id": crownerId,
				"tag_id":     tagId,
			})
		}

		_, err = tx.NamedExecContext(ctx, query, tagMaps)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to bulk insert tags")
			return res, err
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-CreatePubEvent failed to commit transaction")
		return res, err
	}

	res.Crowner = crowner
	res.Detail = crownerEvent

	return res, nil
}

func (r *crownerRepo) ListPubEvents(ctx context.Context, req *dto.ListPubEventRequest) ([]domain.ListPubEventResult, error) {
	panic("TODO: Implement")
}
