package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure"
	"codebase-app/internal/module/crowner/ports"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"time"

	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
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
			id, crowner_id, user_id, timezone_id, date_time, price
		) VALUES (
			:id, :crowner_id, :user_id, :timezone_id, :date_time, :price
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

func (r *crownerRepo) DeleteFile(ctx context.Context, req *dto.DeleteFileRequest) error {
	panic("TODO: Implement")
}

func (r *crownerRepo) UploadFile(ctx context.Context, req *dto.UploadFileRequest) (domain.UploadFileResult, error) {
	var res = domain.UploadFileResult{}

	if req.File == nil {
		return res, errmsg.NewHttpErrors(400, "file", "file is required")
	}

	var (
		filename = pkg.SanitizeFilename(req.File.Filename, true)
		uploader = manager.NewUploader(r.storage)
	)

	f, err := req.File.Open()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UploadFile Error while opening file")
		return res, err
	}
	defer f.Close()

	result, err := uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(infrastructure.Envs.CrownersStorage.Bucket),
		Key:    aws.String(filename),
		Body:   f,
		ACL:    types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::userRepo-UploadFile Error while uploading file")
		return res, err
	}

	res.Filename = filename
	res.Url = result.Location

	return res, nil
}
