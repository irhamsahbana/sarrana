package repository

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"encoding/base64"
	"time"

	"github.com/lib/pq"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (r *userRepo) Register(ctx context.Context, req *dto.RegisterRequest) (domain.RegisterResult, error) {
	var (
		userId       = ulid.Make().String()
		userDetailId = ulid.Make().String()
		tokenId      = ulid.Make().String()

		res  = domain.RegisterResult{}
		user = domain.User{
			Id:    userId,
			Fname: req.Fname,
			Lname: req.Lname,
			Email: req.Email,
			Pass:  req.Pass,
		}
		userDetail = domain.UserDetail{
			Id:        userDetailId,
			UserId:    userId,
			CityId:    req.CityId,
			Dob:       &req.Dob,
			Subscribe: req.Subscribe,
		}
	)

	confirmationKeyBytes, err := bcrypt.GenerateFromPassword([]byte(user.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error while generating confirmation key")
		return res, err
	}

	var (
		confirmationKey      = base64.StdEncoding.EncodeToString([]byte(confirmationKeyBytes))
		tokenConfirmationExp = time.Now().UTC().Add(time.Hour * 24)
		tokenBody            = "key=" + userId + "&confirmation_key=" + confirmationKey

		token = domain.EmailVerificationToken{
			Id:             tokenId,
			UserId:         userId,
			Token:          tokenBody,
			ExpirationDate: tokenConfirmationExp,
		}
	)

	query := `
		INSERT INTO users (
			id,
			role_id,
			first_name,
			last_name,
			email,
			password
		)
		VALUES (
			:id,
			(SELECT id FROM roles WHERE name = 'client'),
			:first_name,
			:last_name,
			:email,
			:password
		)
		RETURNING *
	`

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error while starting transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error occurred, rolling back transaction")
			if err = tx.Rollback(); err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error while rolling back transaction")
			}
		}
	}()

	nstmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error while preparing query")
		return res, err
	}
	defer nstmt.Close()

	err = nstmt.QueryRowxContext(ctx, &user).StructScan(&user)
	if err != nil {
		if errPq, ok := err.(*pq.Error); ok {
			if errPq.Code == "23505" {
				switch errPq.Constraint {
				case "users_email_role_id_key":
					log.Warn().Err(err).Any("payload", req).Msg("repo::Register - Email already registered")
					return res, errmsg.NewHttpErrors(409).Message("You are already a registered member. Please sign in").Add("email", "email already registered")
				default:
					log.Warn().Err(err).Any("payload", req).Msg("repo::Register - Unknown constraint violation")
					return res, errmsg.NewHttpErrors(500)
				}
			}
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error while executing query")
		return res, err
	}

	// insert into user_details
	query = `
		INSERT INTO user_details (
			id,
			user_id,
			city_id,
			dob,
			subscribe_newsletter,
			coordinates
		)
		VALUES (
			:id,
			:user_id,
			:city_id,
			:dob,
			:subscribe_newsletter,
			ST_GeomFromText(
				'POINT(' || (SELECT longitude FROM cities WHERE id = :city_id LIMIT 1) || ' ' || (SELECT latitude FROM cities WHERE id = :city_id LIMIT 1) || ')'
				, 4326
			)
		)
		RETURNING
			*
	`

	nstmt2, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error while preparing query")
		return res, err
	}
	defer nstmt2.Close()

	err = nstmt2.QueryRowxContext(ctx, &userDetail).StructScan(&userDetail)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error while executing query")
		return res, err
	}

	// insert into email_verification_tokens
	query = `
		INSERT INTO email_verification_tokens (
			id,
			user_id,
			token,
			expiration_date
		) VALUES (:id, :user_id, :token, :expiration_date)
		RETURNING *
	`

	nstmt3, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error while preparing query")
		return res, err
	}
	defer nstmt3.Close()

	err = nstmt3.QueryRowxContext(ctx, &token).StructScan(&token)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error while executing query")
		return res, err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::Register - Error while committing transaction")
		return res, err
	}

	res.User = user
	res.Detail = userDetail
	res.Token = token

	return res, nil
}
