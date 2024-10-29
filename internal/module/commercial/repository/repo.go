package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"codebase-app/internal/module/user/domain"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

var _ ports.CommercialRepository = &commercialRepo{}

type commercialRepo struct {
	db             *sqlx.DB
	emailPublisher jetstream.Publisher
}

func NewCommercialRepository() *commercialRepo {
	return &commercialRepo{
		db:             adapter.Adapters.CrownersPostgres,
		emailPublisher: adapter.Adapters.EmailPublisher,
	}
}

func (r *commercialRepo) RegisterCommercial(
	ctx context.Context,
	req *entity.RegisterCommercialReq,
) (entity.RegisterCommercialResult, error) {
	res := entity.RegisterCommercialResult{}
	res.Email = req.Email

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Failed to begin transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Failed to rollback transaction")
			}
		} else {
			err = tx.Commit()
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Failed to commit transaction")
			}
		}
	}()

	userId := ulid.Make().String()
	query := `
		INSERT INTO users (
			id, role_id, first_name, last_name, email, password
		) VALUES (
		 	?, (SELECT id FROM roles WHERE name = 'commercial'), ?, ?, ?, ?
		)
	`

	//hash password
	hashedPass, err := pkg.HashPassword(req.Pass)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Failed to hash password")
		return res, err
	}

	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		userId, req.Fname, req.Lname, req.Email, hashedPass,
	)
	if err != nil {
		if errPq, ok := err.(*pq.Error); ok {
			if errPq.Code == "23505" {
				switch errPq.Constraint {
				case "users_email_role_id_key":
					log.Warn().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Email already registered")
					return res, errmsg.NewHttpErrors(409).Message("Email already registered in commercials")
				default:
					log.Warn().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Unknown constraint violation")
					return res, errmsg.NewHttpErrors(500)
				}
			}
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Failed to insert user")
		return res, err
	}

	// create service if service not exist
	var serviceOtherId string
	if req.ServiceOther != "" {
		query := `
			INSERT INTO commercial_services (
				id, name, is_accepted
			) VALUES (
				?, ?, FALSE
			)
		`
		serviceOtherId = ulid.Make().String()
		_, err = tx.ExecContext(ctx, r.db.Rebind(query), serviceOtherId, req.ServiceOther)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Failed to insert service")
			return res, err
		}
	}

	commercialId := ulid.Make().String()
	query = `
		INSERT INTO commercials (
			id, user_id, city_id, service_id, name
		) VALUES (
			?, ?, ?, ?, ?
		)
	`
	var serviceId string
	if req.ServiceId == "" {
		serviceId = serviceOtherId
	} else {
		serviceId = req.ServiceId
	}
	_, err = tx.ExecContext(ctx, r.db.Rebind(query),
		commercialId, userId, req.ServingCityId, serviceId, req.CommercialName,
	)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Failed to insert commercial")
		return res, err
	}

	// generate email verification token
	confirmationKeyBytes, err := bcrypt.GenerateFromPassword([]byte(req.Email), bcrypt.DefaultCost)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Error while generating confirmation key")
	}

	var (
		confirmationKey      = string(confirmationKeyBytes)
		tokenConfirmationExp = time.Now().UTC().Add(time.Hour * 24)
		tokenBody            = "key=" + userId + "&confirmation_key=" + confirmationKey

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
		log.Error().Err(err).Any("payload", req).Msg("repo::RegisterCommercial - Failed to insert email verification token")
		return res, err
	}

	return res, nil
}

func (r *commercialRepo) GetCommercialServices(ctx context.Context) ([]entity.CommercialService, error) {
	var result = make([]entity.CommercialService, 0)

	query := `
		SELECT
			*
		FROM
			commercial_services
		WHERE
		 	is_accepted = TRUE
		ORDER BY
			name ASC
	`

	err := r.db.SelectContext(ctx, &result, query)
	if err != nil {
		log.Error().Err(err).Msg("repo::GetCommercialServices - Failed to query")
		return nil, err
	}

	return result, nil
}
