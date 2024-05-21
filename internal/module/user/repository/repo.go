package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/user/domain"
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/ports"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

type userRepo struct {
	db             *sqlx.DB
	emailPublisher jetstream.Publisher
}

func NewUserRepo() ports.UserRepository {
	return &userRepo{
		db:             adapter.Adapters.CrownersPostgres,
		emailPublisher: adapter.Adapters.EmailPublisher,
	}
}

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

	confirmationKeyBytes, err := bcrypt.GenerateFromPassword([]byte(req.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-Register Error while generating confirmation key")
		return res, err
	}

	var (
		confirmationKey      = string(confirmationKeyBytes)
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
		log.Error().Err(err).Msg("repository::userRepo-Register Error while starting transaction")
		return res, err
	}
	defer tx.Rollback()

	nstmt, err := tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-Register Error while preparing query")
		return res, err
	}

	err = nstmt.QueryRowxContext(ctx, &user).StructScan(&user)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-Register Error while executing query")
		return res, err
	}

	// insert into user_details
	query = `
		INSERT INTO user_details (
			id,
			user_id,
			city_id,
			dob,
			subscribe_newsletter
		)
		VALUES (
			:id,
			:user_id,
			:city_id,
			:dob,
			:subscribe_newsletter
		)
		RETURNING *
	`

	nstmt, err = tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-Register Error while preparing query")
		return res, err
	}

	err = nstmt.QueryRowxContext(ctx, &userDetail).StructScan(&userDetail)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-Register Error while executing query")
		return res, err
	}

	// insert into email_verification_tokens
	query = `
		INSERT INTO email_verification_tokens (
			id,
			user_id,
			token,
			expiration_date
		) VALUES ( :id, :user_id, :token, :expiration_date )
		RETURNING *
	`

	nstmt, err = tx.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-Register Error while preparing query")
		return res, err
	}

	err = nstmt.QueryRowxContext(ctx, &token).StructScan(&token)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-Register Error while executing query")
		return res, err
	}

	err = tx.Commit()
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-Register Error while committing transaction")
		return res, err
	}

	res.User = user
	res.Detail = userDetail
	res.Token = token

	return res, nil
}

func (r *userRepo) Login(ctx context.Context, req *dto.LoginRequest) (domain.LoginResult, error) {
	var (
		user = domain.User{}
		role = domain.Role{}
		res  = domain.LoginResult{}
	)

	query := `
		SELECT
			id,
			role_id,
			first_name,
			last_name,
			email,
			password,
			email_verified_at,
			created_at
		FROM
			users
		WHERE
			email = $1
	`

	err := r.db.GetContext(ctx, &user, query, req.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return res, errmsg.NewHttpErrors(400, "email", "invalid credentials.")
		}
		log.Error().Err(err).Msg("repository::userRepo-Login Error while executing query")
		return res, err
	}

	// compare password
	isValidPassword := pkg.ComparePassword(user.Pass, req.Pass)
	if !isValidPassword {
		log.Warn().Msg("repository::userRepo-Login Invalid credentials")
		return res, errmsg.NewHttpErrors(400, "email", "Invalid credentials")
	}

	query = `
		SELECT
			name
		FROM
			roles
		WHERE
			id = $1
	`

	err = r.db.GetContext(ctx, &role, query, user.RoleId)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-Login Error while executing query")
		return res, err
	}

	query = `
		UPDATE
			users
		SET
			last_login = NOW()
		WHERE
			id = $1
	`

	_, err = r.db.ExecContext(ctx, query, user.Id)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-Login Error while executing query")
		return res, err
	}

	res.User = user
	res.Role = role

	return res, nil
}

func (r *userRepo) VerifyEmail(ctx context.Context, req *dto.EmailVerificationRequest) (domain.User, error) {
	panic("not implemented") // TODO: Implement
}

func (r *userRepo) ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) (domain.User, error) {
	panic("not implemented") // TODO: Implement
}

func (r *userRepo) PublishEmailVerification(ctx context.Context, payload *dto.EmailVerificationEventPayload) error {
	var (
		pub = r.emailPublisher
	)

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-PublishEmailVerification Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, dto.SubjectEmailVerification, payloadBytes)
	if err != nil {
		log.Error().Err(err).Msg("repository::userRepo-PublishEmailVerification Error while publishing message")
		return err
	}

	return nil
}
