package pg

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"codebase-app/internal/infrastructure"
	pkg "codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type NewsletterRepository struct {
	db        *sqlx.DB
	storage   *s3.Client
	eventRepo ports.EventRepository
}

func NewNewsletterRepository(e ports.EventRepository) ports.NewsletterRepository {
	return &NewsletterRepository{
		db:        adapter.Adapters.VenatronicsPostgres,
		storage:   adapter.Adapters.ExcelProductStorage,
		eventRepo: e,
	}
}

func (r *NewsletterRepository) CreateNewsletter(ctx context.Context, req *dto.CreateNewsletterRequest) (*domain.Newsletter, error) {
	query := `
		INSERT INTO
			newsletters (
				user_id,
				subject,
				body,
				img_filename,
				img_path
			)
		VALUES (:user_id, :subject, :body, :img_filename, :img_path)
	`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-CreateNewsletter - Error while preparing query")
		return nil, err
	}
	defer nstmt.Close()

	data := &domain.Newsletter{
		UserId:      req.UserId,
		Subject:     req.Subject,
		Body:        req.Body,
		ImgFilename: req.ImgFilename,
		ImgPath:     req.Url,
	}

	_, err = nstmt.ExecContext(ctx, data)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-CreateNewsletter - Error while executing query")
		return nil, err
	}

	return data, nil
}

func (r *NewsletterRepository) NewsletterList(ctx context.Context, req *dto.NewsletterListRequest) ([]*domain.Newsletter, *dto.Meta, error) {
	type (
		selectedNewsletter struct {
			Total int64 `db:"total"`
			domain.Newsletter
		}
	)

	var (
		selectedNewsletters = make([]*selectedNewsletter, 0)
		newsletters         = make([]*domain.Newsletter, 0)
		meta                = &dto.Meta{}
		offset              = (req.Page - 1) * req.Paginate
		args                = make(map[string]interface{})
		sortBy              = "created_at"
		SortType            = "desc"
	)

	meta.Paginate = req.Paginate
	meta.Page = req.Page

	args["limit"] = meta.Paginate
	args["offset"] = offset
	args["sort_by"] = sortBy
	args["sort_type"] = SortType

	if req.SortBy != "" {
		sortBy = req.SortBy
	}

	if req.SortType != "" {
		SortType = req.SortType
	}

	query := `
		SELECT
			count(*) OVER() AS total,
			id,
			subject,
			created_at
		FROM newsletters
		WHERE deleted_at IS NULL
	`

	if req.WithSoftDelete {
		query = `
			SELECT
				count(*) OVER() AS total,
				id,
				subject,
				created_at
			FROM newsletters
		`
	}

	if req.Keyword != "" {
		if req.WithSoftDelete {
			query += ` WHERE keyword_tsvector @@ to_tsquery('english', :keyword)`
		} else {
			query += ` AND keyword_tsvector @@ to_tsquery('english', :keyword)`
		}
		formattedKeywords := pkg.FormatKeywords(req.Keyword)
		args["keyword"] = formattedKeywords
	}

	query += ` ORDER BY ` + sortBy + ` ` + SortType + ` LIMIT :limit OFFSET :offset`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-NewsletterList - Error while preparing query")
		return nil, meta, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &selectedNewsletters, args)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-NewsletterList - Error while executing query")
		return nil, meta, err
	}

	if len(selectedNewsletters) > 0 {
		meta.TotalData = selectedNewsletters[0].Total
	}
	meta.Page = req.Page
	meta.Paginate = req.Paginate
	meta.TotalPage = meta.CountTotalPage()

	for _, v := range selectedNewsletters {
		newsletters = append(newsletters, &v.Newsletter)
	}

	return newsletters, meta, nil
}

func (r *NewsletterRepository) NewsletterDetail(ctx context.Context, req *dto.NewsletterDetailRequest) (*domain.Newsletter, *domain.User, error) {
	var (
		data = &domain.Newsletter{}
		user = &domain.User{}
	)

	query := `SELECT
		id,
		user_id,
		subject,
		body,
		img_path
	FROM newsletters WHERE id = $1 AND deleted_at IS NULL`

	if req.WithSoftDelete {
		query = `SELECT * FROM newsletters WHERE id = $1`
	}

	err := r.db.GetContext(ctx, data, query, req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			msg := "newsletter not found or has been deleted."
			if req.WithSoftDelete {
				msg = "newsletter not found."
			}
			return nil, nil, errmsg.NewHttpErrors(404, "id", msg)
		}
		log.Error().Err(err).Msg("repository::NewsletterRepository-NewsletterDetail - Error while executing query")
		return nil, nil, err
	}

	err = r.db.GetContext(ctx, user, `SELECT * FROM users WHERE id = $1`, data.UserId)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-NewsletterDetail - Error while executing query")
		return nil, nil, err
	}

	return data, user, nil
}

func (r *NewsletterRepository) DeleteNewsletter(ctx context.Context, req *dto.DeleteNewsletterRequest) error {
	query := `
		UPDATE
			newsletters
		SET
			deleted_at = NOW()
		WHERE
			id = $1 AND
			deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, query, req.Id)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-DeleteNewsletter - Error while executing query")
		return err
	}

	return nil
}

func (r *NewsletterRepository) UpdateNewsletter(ctx context.Context, req *dto.UpdateNewsletterRequest) (*domain.Newsletter, error) {
	query := `
		UPDATE
			newsletters
		SET
			updated_at = NOW(),
			subject = :subject,
			body = :body
	`

	data := &domain.Newsletter{
		Id:      req.Id,
		Subject: req.Subject,
		Body:    req.Body,
	}

	if req.ImgPath != nil {
		query = `
		UPDATE
			newsletters
		SET
			updated_at = NOW(),
			subject = :subject,
			body = :body,
			img_filename = :img_filename,
			img_path = :img_path
		`

		data.ImgPath = req.ImgPath
		data.ImgFilename = req.ImgFilename
	}

	query += `
		WHERE
			id = :id AND
			deleted_at IS NULL
		`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-UpdateNewsletter - Error while preparing query")
		return nil, err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, data)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-UpdateNewsletter - Error while executing query")
		return nil, err
	}

	return data, nil
}

func (r *NewsletterRepository) SendNewsletter(ctx context.Context, req *dto.SendNewsletterRequest) error {
	emails, err := r.SendNewsletterEmails(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-SendNewsletter - Error while getting email list")
		return err
	}

	nl, _, err := r.NewsletterDetail(ctx, &dto.NewsletterDetailRequest{Id: req.NewsletterId})
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-SendNewsletter - Error while getting newsletter detail")
		return err
	}

	// wait group
	wg := &sync.WaitGroup{}
	wg.Add(len(emails))

	// send email to email list
	for _, email := range emails {
		go func(email string) {
			err = r.eventRepo.PublishEmailNewsletter(ctx, wg, email, nl.Subject, nl.Body, nl.ImgPath)
			if err != nil {
				log.Error().Err(err).Msg("repository::NewsletterRepository-SendNewsletter - Error while publishing email newsletter")
			}
		}(email)
	}

	wg.Wait()

	return nil
}

func (r *NewsletterRepository) SendNewsletterEmails(ctx context.Context, req *dto.SendNewsletterRequest) (emails []string, err error) {
	var (
		users = make([]*domain.User, 0)
		query string
		args  = make(map[string]interface{})
	)

	if req.UsersFrom == "users" {
		query = `
			SELECT
				email
			FROM
				users
			WHERE
				role_id = (SELECT id FROM roles WHERE name = 'client') AND
				deleted_at IS NULL AND
				email_verified_at IS NOT NULL
			`

		if req.Users.Email != "" {
			query += ` AND email ILIKE :email`
			args["email"] = "%" + req.Users.Email + "%"
		}

		if req.Users.Name != "" {
			query += ` AND (first_name ILIKE :name OR last_name ILIKE :name)`
			args["name"] = "%" + req.Users.Name + "%"
		}

		if req.Users.SubscribeNewsletter != "all" {
			query += ` AND subscribe_newsletter = :subscribe_newsletter`
			args["subscribe_newsletter"] = req.Users.SubscribeNewsletter == "true"
		}
	} else if req.UsersFrom == "leads" {
		query = `
			SELECT DISTINCT
				u.email
			FROM
				leads l
			LEFT JOIN
				users u ON l.user_id = u.id
			WHERE
				u.deleted_at IS NULL AND
				u.email_verified_at IS NOT NULL AND
				u.subscribe_newsletter = true
			`

		if req.Leads.SearchKeyword != "" {
			query += ` AND l.search_keyword ILIKE :search_keyword`
			args["search_keyword"] = "%" + req.Leads.SearchKeyword + "%"
		}

		if req.Leads.SearchResult != "all" {
			query += ` AND l.is_product_found = :is_product_found`
			args["is_product_found"] = req.Leads.SearchResult == "true"
		}

		if req.Leads.UserName != "" {
			query += ` AND u.first_name ILIKE :user_name`
			args["user_name"] = "%" + req.Leads.UserName + "%"
		}

		if req.Leads.UserEmail != "" {
			query += ` AND u.email ILIKE :user_email`
			args["user_email"] = "%" + req.Leads.UserEmail + "%"
		}
	} else if req.UsersFrom == "product_inquiries" {
		query = `
			SELECT DISTINCT
				u.email
			FROM
				product_inquiries pi
			LEFT JOIN
				users u ON pi.user_id = u.id
			LEFT JOIN
				products p ON pi.product_ulid = p.ulid
			WHERE
				u.deleted_at IS NULL AND
				u.email_verified_at IS NOT NULL AND
				u.subscribe_newsletter = true
			`

		if req.ProductInquiries.Email != "" {
			query += ` AND u.email ILIKE :email`
			args["email"] = "%" + req.ProductInquiries.Email + "%"
		}

		if req.ProductInquiries.Manufacturer != "" {
			query += ` AND p.manufacturer ILIKE :manufacturer`
			args["manufacturer"] = "%" + req.ProductInquiries.Manufacturer + "%"
		}

		if req.ProductInquiries.ActionTaken != "all" {
			query += ` AND pi.action_taken = :action_taken`
			args["action_taken"] = req.ProductInquiries.ActionTaken == "true"
		}

		if req.ProductInquiries.Name != "" {
			query += ` AND (u.first_name ILIKE :name OR u.last_name ILIKE :name)`
			args["name"] = "%" + req.ProductInquiries.Name + "%"
		}
	}

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-SendNewsletter - Error while preparing query")
		return nil, err
	}
	defer nstmt.Close()

	err = nstmt.SelectContext(ctx, &users, args)
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-SendNewsletter - Error while executing query")
		return nil, err
	}

	for _, v := range users {
		emails = append(emails, v.Email)
	}

	return emails, nil
}

func (r *NewsletterRepository) SaveImgToStorage(ctx context.Context, req *dto.CreateNewsletterRequest) (url string, err error) {
	if req.Img == nil {
		return "", errmsg.NewHttpErrors(400, "img", "image is required")
	}

	f, err := req.Img.Open()
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-SaveImgToStorage - Error while opening file")
		return "", err
	}

	defer func() {
		if err := f.Close(); err != nil {
			log.Error().Err(err).Msg("repository::NewsletterRepository-SaveImgToStorage - Error while closing file")
		}
	}()

	// save file to storage
	uploader := manager.NewUploader(r.storage)
	filename := pkg.SanitizeFilename(req.Img.Filename, true)

	result, err := uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(infrastructure.Envs.ExcelProductStorage.Bucket),
		Key:    aws.String(filename),
		Body:   f,
		ACL:    types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-SaveImgToStorage - Error while uploading file")
		return "", err
	}

	req.ImgFilename = &filename

	return result.Location, nil
}

func (r *NewsletterRepository) UpdateImgToStorage(ctx context.Context, req *dto.UpdateNewsletterRequest) (url string, err error) {
	if req.Img == nil { // if no image uploaded
		return "", nil
	}

	f, err := req.Img.Open()
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-UpdateImgToStorage - Error while opening file")
		return "", err
	}

	defer func() {
		if err := f.Close(); err != nil {
			log.Error().Err(err).Msg("repository::NewsletterRepository-UpdateImgToStorage - Error while closing file")
		}
	}()

	// delete object on aws storage
	if req.ImgFilename != nil {
		_, err = r.storage.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(infrastructure.Envs.ExcelProductStorage.Bucket),
			Key:    req.ImgFilename,
		})
		if err != nil {
			log.Error().Err(err).Msg("repository::NewsletterRepository-UpdateImgToStorage - Error while deleting object")
			return "", err
		}
	}

	// save file to storage
	filename := pkg.SanitizeFilename(req.Img.Filename, true)
	uploader := manager.NewUploader(r.storage)
	result, err := uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(infrastructure.Envs.ExcelProductStorage.Bucket),
		Key:    aws.String(filename),
		Body:   f,
		ACL:    types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		log.Error().Err(err).Msg("repository::NewsletterRepository-UpdateImgToStorage - Error while uploading file")
		return "", err
	}

	req.ImgFilename = &filename
	req.ImgPath = &result.Location

	return result.Location, nil
}
