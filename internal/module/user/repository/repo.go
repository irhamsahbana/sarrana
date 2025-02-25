package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure/config"
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/entity"
	"codebase-app/internal/module/user/ports"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"database/sql"

	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

var _ ports.UserRepository = &userRepo{}

type userRepo struct {
	db             *sqlx.DB
	storage        *s3.Client
	emailPublisher jetstream.Publisher
}

func NewUserRepo() *userRepo {
	return &userRepo{
		db:             adapter.Adapters.CrownersPostgres,
		storage:        adapter.Adapters.CrownersStorage,
		emailPublisher: adapter.Adapters.EmailPublisher,
	}
}

func (r *userRepo) UserProfile(ctx context.Context, req *entity.UserProfileRequest) (entity.UserProfileResponse, error) {
	var (
		res entity.UserProfileResponse
	)

	query := `
		SELECT
			u.id,
			u.first_name,
			u.last_name,
			ud.profile_picture_url,
			ud.about,
			st.name AS province,
			ct.name AS city
		FROM
			users u
		LEFT JOIN
			user_details ud ON u.id = ud.user_id
		LEFT JOIN
			cities ct ON ud.city_id = ct.id
		LEFT JOIN
			states st ON ct.state_id = st.id
		WHERE
			u.id = ?
			AND u.deleted_at IS NULL
	`

	err := r.db.GetContext(ctx, &res, r.db.Rebind(query), req.ProfileUserId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::UserProfile - User not found")
			return res, errmsg.NewHttpErrors(404, errmsg.WithMessage("User not found"))
		}

		log.Error().Err(err).Any("payload", req).Msg("repo::UserProfile - Error while fetching user profile")
		return res, err
	}

	return res, nil
}

func (r *userRepo) UpdateInterest(ctx context.Context, req *dto.UpdateInterestRequest) error {
	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateInterest - Error while starting transaction")
		return err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateInterest - Error occurred, rolling back transaction")
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::UpdateInterest - Error while rolling back transaction")
			}
		}
	}()

	query := `
		DELETE FROM users_tags
		WHERE user_id = $1
	`

	_, err = tx.ExecContext(ctx, query, req.UserId)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateInterest - Error while deleting user tags")
		return err
	}

	query = `
		INSERT INTO users_tags (
			id,
			user_id,
			tag_id
		)
		VALUES (:id, :user_id, :tag_id)
	`

	// Create a map to hold the parameter values
	params := make([]map[string]any, len(req.Interests))
	for i, tagId := range req.Interests {
		params[i] = map[string]any{
			"id":      ulid.Make().String(),
			"user_id": req.UserId,
			"tag_id":  tagId,
		}
	}

	// Bulk insert
	_, err = tx.NamedExecContext(ctx, query, params)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateInterest - Error while inserting user tags")
		return err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateInterest - Error while committing transaction")
		return err
	}

	return nil
}

func (r *userRepo) UpdateProfile(ctx context.Context, req *dto.UpdateProfileRequest) error {
	var (
		err  error
		user = domain.User{
			Id:    req.UserId,
			Fname: req.Fname,
			Lname: req.Lname,
		}

		userDetail = domain.UserDetail{
			UserId:    req.UserId,
			CityId:    req.CityId,
			Subscribe: req.Subscribe,
			Dob:       &req.Dob,
			About:     req.About,
		}
	)

	query := `
		UPDATE
			users
		SET
			first_name = :first_name,
			last_name = :last_name
		WHERE
			id = :id
	`

	// start transaction
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Error while starting transaction")
		return err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Error occurred, rolling back transaction")
			if err = tx.Rollback(); err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Error while rolling back transaction")
			}
		}
	}()

	nstmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Error while preparing query")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, user)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Error while executing query")
		return err
	}

	query = `
		UPDATE
			user_details
		SET
			city_id = :city_id,
			subscribe_newsletter = :subscribe_newsletter,
			dob = :dob,
			about = :about
		WHERE
			user_id = :user_id
	`

	nstmt2, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Error while preparing query")
		return err
	}
	defer nstmt2.Close()

	_, err = nstmt2.ExecContext(ctx, userDetail)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Error while executing query")
		return err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Error while committing transaction")
		return err
	}

	return nil
}

func (r *userRepo) UpdateEmail(ctx context.Context, req *dto.UpdateEmailRequest) error {
	var (
		user = domain.User{
			Id:    req.UserId,
			Email: req.Email,
		}
	)

	query := `
		UPDATE
			users
		SET
			email = :email,
			email_verified_at = NULL
		WHERE
			id = :id
	`

	_, err := r.db.NamedExecContext(ctx, query, user)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateEmail - Error while updating email")
		return err
	}

	return nil
}

func (u *userRepo) UpdatePhoneNumber(ctx context.Context, req *dto.UpdatePhoneRequest) error {
	var (
		detail = domain.UserDetail{
			UserId: req.UserId,
			Phone:  &req.Phone,
		}
	)

	query := `
		UPDATE
			user_details
		SET
			phone_number = :phone_number,
			phone_number_verified_at = NULL
		WHERE
			user_id = :user_id
	`

	_, err := u.db.NamedExecContext(ctx, query, detail)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdatePhoneNumber - Error while updating phone number")
		return err
	}

	return nil
}

func (r *userRepo) UpdateBusinessPhoneNumber(ctx context.Context, req *dto.UpdatePhoneRequest) error {
	type oldPhone struct {
		Phone                 *string `db:"phone_number"`
		PhoneNumberVerifiedAt *string `db:"phone_number_verified_at"`
	}

	var (
		op oldPhone
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateBusinessPhoneNumber - Error while starting transaction")
		return err
	}
	defer tx.Rollback()

	query := `
		SELECT
			phone_number,
			phone_number_verified_at
		FROM
			businesses
		WHERE
			user_id = ?
			AND deleted_at IS NULL
	`

	if err := tx.GetContext(ctx, &op, r.db.Rebind(query), req.UserId); err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Any("payload", req).Msg("repo::UpdateBusinessPhoneNumber - Business not found")
			return errmsg.NewHttpErrors(404, errmsg.WithMessage("Business not found"))
		}

		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateBusinessPhoneNumber - Error while fetching business phone number")
		return err
	}

	if op.Phone != nil && *op.Phone == req.Phone {
		return nil
	}

	queryCheck := `
		SELECT EXISTS (
			SELECT 1
			FROM businesses
			WHERE phone_number = ?
			AND user_id != ?
		)
	`

	var exists bool
	if err := tx.GetContext(ctx, &exists, r.db.Rebind(queryCheck), req.Phone, req.UserId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateBusinessPhoneNumber - Error while checking phone number")
		return err
	}

	if exists {
		log.Warn().Any("payload", req).Msg("repo::UpdateBusinessPhoneNumber - Phone number already exists")
		return errmsg.NewHttpErrors(400, errmsg.WithMessage("Phone number already used"))
	}

	query = `
		UPDATE
			businesses
		SET
			phone_number = ?,
			phone_number_verified_at = NULL
		WHERE
			user_id = ?
	`

	if _, err := tx.ExecContext(ctx, r.db.Rebind(query), req.Phone, req.UserId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateBusinessPhoneNumber - Error while updating business phone number")
		return err
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateBusinessPhoneNumber - Error while committing transaction")
		return err
	}

	return nil
}

func (r *userRepo) DeleteBusinessPhoneNumber(ctx context.Context, req *dto.DeletePhoneRequest) error {
	query := `
		UPDATE businesses
		SET
			phone_number = NULL,
			phone_number_verified_at = NULL
		WHERE user_id = ?
	`

	if _, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.UserId); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteBusinessPhoneNumber - Error while deleting business phone number")
		return err
	}

	return nil
}

func (r *userRepo) UpdateProfilePicture(ctx context.Context, req *dto.UpdateProfilePicRequest) error {
	var (
		user = domain.UserDetail{
			UserId:         req.UserId,
			ProfilePicURL:  req.ProfilePicURL,
			ProfilePicName: req.ProfilePicName,
		}
	)

	query := `
		UPDATE
			user_details
		SET
			profile_picture_url = :profile_picture_url,
			profile_picture_filename = :profile_picture_filename
		WHERE
			user_id = :user_id
	`

	_, err := r.db.NamedExecContext(ctx, query, user)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateProfile - Picture Error while updating profile picture")
		return err
	}

	return nil
}

func (r *userRepo) DeleteFile(ctx context.Context, req *dto.DeleteFileRequest) error {
	_, err := r.storage.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(config.Envs.CrownersStorage.Bucket),
		Key:    aws.String(req.FileName),
	})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteFile - Error while deleting file")
		return err
	}

	return nil
}

func (r *userRepo) UploadFile(ctx context.Context, req *dto.UploadFileRequest) (domain.UploadFileResult, error) {
	var res = domain.UploadFileResult{}

	if req.File == nil {
		return res, errmsg.NewHttpErrors(400, errmsg.WithErrors("file", "file is required"))
	}

	var (
		filename = pkg.SanitizeFilename(req.File.Filename, true)
		uploader = manager.NewUploader(r.storage)
	)

	f, err := req.File.Open()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UploadFile - Error while opening file")
		return res, err
	}
	defer f.Close()

	result, err := uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(config.Envs.CrownersStorage.Bucket),
		Key:    aws.String(filename),
		Body:   f,
		ACL:    types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::UploadFile - Error while uploading file")
		return res, err
	}

	res.Filename = filename
	res.Url = result.Location

	return res, nil
}
