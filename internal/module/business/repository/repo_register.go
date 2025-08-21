package repository

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/user/domain"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"encoding/base64"
	"math/rand/v2"
	"net/url"
	"time"

	"github.com/pgvector/pgvector-go"

	"github.com/lib/pq"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (r *businessRepo) RegisterPersonal(ctx context.Context, req *entity.RegisterPersonalReq) (entity.RegisterResult, error) {
	var res entity.RegisterResult

	res.Email = req.Email

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Failed to begin transaction")
		return res, err
	}
	defer tx.Rollback()

	userId := ulid.Make().String()
	query := `
		INSERT INTO users (
			id, role_id, first_name, last_name, email, password, username
		) VALUES (
		 	?, (SELECT id FROM roles WHERE name = 'business'), ?, ?, ?, ?, ?
		)
	`

	//hash password
	hashedPass, err := pkg.HashPassword(req.Pass)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Failed to hash password")
		return res, err
	}

	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		userId, req.Fname, req.Lname, req.Email, hashedPass, req.Username,
	)
	if err != nil {
		if errPq, ok := err.(*pq.Error); ok {
			if errPq.Code == "23505" {
				switch errPq.Constraint {
				case "users_email_role_id_key":
					log.Warn().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Email already registered")
					return res, errmsg.NewHttpErrors(409).Message("You are already a registered member. Please sign in").Add("email", "email already registered")
				case "users_username_role_id_key":
					log.Warn().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Username already registered")
					return res, errmsg.NewHttpErrors(409).Message("Username already taken").Add("username", "username already registered")
				default:
					log.Warn().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Unknown constraint violation")
					return res, errmsg.NewHttpErrors(500)
				}
			}
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Failed to insert user")
		return res, err
	}

	businessId := ulid.Make().String()
	query = `
		WITH city AS (
			SELECT latitude, longitude FROM cities WHERE id = ?
		)
		INSERT INTO businesses (
			id, user_id, city_id, name, address, latitude, longitude
		) VALUES (
			?, ?, ?, ?, ?, (SELECT latitude FROM city), (SELECT longitude FROM city)
		)
	`

	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		req.CityId,
		businessId, userId, req.CityId, req.Fname+" "+req.Lname, req.Address,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Failed to insert business")
		return res, err
	}

	// generate email verification token
	confirmationKeyBytes, err := bcrypt.GenerateFromPassword([]byte(req.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Error while generating confirmation key")
	}

	var (
		confirmationKey      = base64.StdEncoding.EncodeToString([]byte(confirmationKeyBytes))
		confirmationkeyURL   = url.QueryEscape(confirmationKey)
		tokenConfirmationExp = time.Now().UTC().Add(time.Hour * 24)
		tokenBody            = "key=" + userId + "&confirmation_key=" + confirmationkeyURL

		token = domain.EmailVerificationToken{
			Id:             ulid.Make().String(),
			UserId:         userId,
			Token:          tokenBody,
			ExpirationDate: tokenConfirmationExp,
		}
	)
	res.Token = token.Token

	query = `
		INSERT INTO email_verification_tokens (
			id, user_id, token, expiration_date
		)
		VALUES (?, ?, ?, ?)
	`
	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		token.Id, token.UserId, token.Token, token.ExpirationDate,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Failed to insert email verification token")
		return res, err
	}

	// generate initial business preferences
	query = `
		INSERT INTO business_preferences (
			business_id, embedding
		) VALUES (
			?, ?
		)
	`

	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		businessId, pgvector.NewVector(initializeUserVector(1024)),
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Failed to insert business preferences")
		return res, err
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterPersonal - Failed to commit transaction")
		return res, err
	}

	return res, nil

}

func (r *businessRepo) RegisterCompany(ctx context.Context, req *entity.RegisterCompanyReq) (entity.RegisterResult, error) {
	var res entity.RegisterResult
	res.Email = req.Email

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCompany - Failed to begin transaction")
		return res, err
	}
	defer tx.Rollback()

	userId := ulid.Make().String()
	query := `
		INSERT INTO users (
			id, role_id, first_name, last_name, email, password
		) VALUES (
		 	?, (SELECT id FROM roles WHERE name = 'business'), ?, ?, ?, ?
		)
	`

	//hash password
	hashedPass, err := pkg.HashPassword(req.Pass)
	if err != nil {
		log.Error().Err(err).Any("payload", req.Log()).Msg("repo::RegisterCompany - Failed to hash password")
		return res, err
	}

	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		userId, req.CompanyName, "", req.Email, hashedPass,
	)
	if err != nil {
		if errPq, ok := err.(*pq.Error); ok {
			if errPq.Code == "23505" {
				switch errPq.Constraint {
				case "users_email_role_id_key":
					log.Warn().Err(err).Any("payload", req.Log()).Msg("repo::RegisterCompany - Email already registered")
					return res, errmsg.NewHttpErrors(409).Message("You are already a registered member. Please sign in").Add("email", "email already registered")
				default:
					log.Warn().Err(err).Any("payload", req.Log()).Msg("repo::RegisterCompany - Unknown constraint violation")
					return res, errmsg.NewHttpErrors(500)
				}
			}
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCompany - Failed to insert user")
		return res, err
	}

	businessId := ulid.Make().String()
	query = `
		WITH city AS (
			SELECT latitude, longitude FROM cities WHERE id = ?
		)
		INSERT INTO businesses (
			id, user_id, city_id, name, address, license_filename, license_url, acceptance_status, business_number,
			latitude, longitude
		) VALUES (
			?, ?, ?, ?, ?, ?, ?, 'in_review', ?,
			(SELECT latitude FROM city), (SELECT longitude FROM city)
		)
	`

	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		req.CityId,
		businessId, userId, req.CityId, req.CompanyName, req.Address, req.BLFilename, req.BLURL, req.BusinessNumber,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req.Log()).Msg("repo::RegisterCompany - Failed to insert business")
		return res, err
	}

	// generate email verification token
	confirmationKeyBytes, err := bcrypt.GenerateFromPassword([]byte(req.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Any("payload", req.Log()).Msg("repo::RegisterPersonal - Error while generating confirmation key")
	}

	var (
		confirmationKey      = base64.StdEncoding.EncodeToString([]byte(confirmationKeyBytes))
		confirmationkeyURL   = url.QueryEscape(confirmationKey)
		tokenConfirmationExp = time.Now().UTC().Add(time.Hour * 24)
		tokenBody            = "key=" + userId + "&confirmation_key=" + confirmationkeyURL

		token = domain.EmailVerificationToken{
			Id:             ulid.Make().String(),
			UserId:         userId,
			Token:          tokenBody,
			ExpirationDate: tokenConfirmationExp,
		}
	)
	res.Token = token.Token

	query = `
		INSERT INTO email_verification_tokens (
			id, user_id, token, expiration_date
		)
		VALUES (?, ?, ?, ?)
	`
	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		token.Id, token.UserId, token.Token, token.ExpirationDate,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req.Log()).Msg("repo::RegisterCompany - Failed to insert email verification token")
		return res, err
	}

	// generate initial business preferences
	query = `
		INSERT INTO business_preferences (
			business_id, embedding
		) VALUES (
			?, ?
		)
	`

	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		businessId, pgvector.NewVector(initializeUserVector(1024)),
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req.Log()).Msg("repo::RegisterCompany - Failed to insert business preferences")
		return res, err
	}

	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Any("payload", req.Log()).Msg("repo::RegisterCompany - Failed to commit transaction")
		return res, err
	}

	return res, nil
}

func initializeUserVector(size int) []float32 {
	vector := make([]float32, size)
	for i := range vector {
		vector[i] = rand.Float32() * 0.1 // Small random values
	}
	return vector
}
