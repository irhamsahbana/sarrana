package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure"
	"codebase-app/internal/module/crowner/ports"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"database/sql"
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

func (r *crownerRepo) DetailEvent(ctx context.Context, req *dto.DetailPubEventRequest) (domain.DetailEventResult, error) {
	var (
		res domain.DetailEventResult
	)

	query := `
		SELECT
			cr.id, cr.title, cr.city_id, ci.state_id AS province_id, cr.user_id, ci.name as city, st.name as province, u.first_name, u.last_name,
			cr.address, cr.latitude, cr.longitude, cr.about, cr.acceptance_status,
			cr.is_visible, cr.image_url, cr.image_filename, cr.created_at, cr.updated_at,
			ce.date_time, ce.timezone_id, CONCAT( tz.label, ' ', '(', tz.gmt_offset, ')') as timezone, ce.rsvp_counter, ce.interest_counter, ce.price,
			cc.id as community_id, cc.title as community_name
		FROM
			crowners cr
		LEFT JOIN
			users u ON cr.user_id = u.id
		LEFT JOIN
			cities ci ON cr.city_id = ci.id
		LEFT JOIN
			states st ON ci.state_id = st.id
		LEFT JOIN
			crowners_event_listings ce ON cr.id = ce.crowner_id
		LEFT JOIN
			crowners cc ON ce.community_id = cc.id
		LEFT JOIN
			timezones tz ON ce.timezone_id = tz.id
		WHERE
			cr.listing_type = 1 AND cr.id = :id
	`

	if req.Role != "admin" && req.Role != "superadmin" {
		query += " AND cr.user_id = :user_id"
	}

	if !req.WithSoftDeleted {
		query += " AND cr.deleted_at IS NULL"
	}

	type queryArgs struct {
		Id     string `db:"id"`
		UserId string `db:"user_id"`
	}
	arg := queryArgs{
		Id:     req.EventId,
		UserId: req.UserId,
	}

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailEvent failed to prepare named context")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.GetContext(ctx, &res, arg)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repository::crownerRepo-DetailEvent event not found")
			return res, errmsg.NewHttpErrors(404, "id", "event not found.")
		}
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailEvent failed to execute named context")
		return res, err
	}

	query = `
		SELECT
			t.id, t.title
		FROM
			crowners_tags ct
		LEFT JOIN
			tags t ON ct.tag_id = t.id
		WHERE
			ct.crowner_id = $1
	`

	err = r.db.SelectContext(ctx, &res.Tags, query, res.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DetailEvent failed to execute named context")
		return res, err
	}

	return res, nil
}

func (r *crownerRepo) UpdateEventVisibility(ctx context.Context, req *dto.UpdatePubEventVisibilityRequest) error {
	query := `
		UPDATE
			crowners
		SET
			is_visible = :is_visible,
			updated_at = NOW()
		WHERE
			id = :id AND user_id = :user_id AND deleted_at IS NULL
	`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEventVisibility failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	arg := map[string]any{
		"id":         req.EventId,
		"user_id":    req.UserId,
		"is_visible": req.Visibility,
	}

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UpdateEventVisibility failed to execute named context")
		return err
	}

	return nil
}

func (r *crownerRepo) DeleteEvent(ctx context.Context, req *dto.DeletePubEventRequest) error {
	query := `
		UPDATE
			crowners
		SET
			deleted_at = NOW()
		WHERE
			id = :id AND user_id = :user_id AND deleted_at IS NULL
	`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DeleteEvent failed to prepare named context")
		return err
	}
	defer nstmt.Close()

	arg := map[string]any{
		"id":      req.EventId,
		"user_id": req.UserId,
	}

	_, err = nstmt.ExecContext(ctx, arg)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DeleteEvent failed to execute named context")
		return err
	}

	return nil
}
