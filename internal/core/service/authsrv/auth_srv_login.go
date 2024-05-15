package authsrv

import (
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/jwthandler"
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func (s *AuthService) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	var (
		claims     jwt.RegisteredClaims
		IsVerified bool
	)

	user, company, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-Login - Error while getting user by email")
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-Login - Error while comparing password")
		return nil, errmsg.NewHttpErrors(400, "email", "Invalid credential.")
	}

	// set token to 1 day
	tokenExpiration := time.Now().UTC().Add(time.Hour * 24)

	// set token to 1 year
	if req.RememberMe {
		tokenExpiration = time.Now().UTC().Add(time.Hour * 24 * 365)
	}

	claims = jwt.RegisteredClaims{
		Issuer:    "codebase-app",
		ExpiresAt: jwt.NewNumericDate(tokenExpiration),
		IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		NotBefore: jwt.NewNumericDate(time.Now().UTC()),
	}

	if user.EmailVerifiedAt != nil {
		IsVerified = true
	}

	customClaims := &jwthandler.CustomClaims{
		UserId:           user.Id,
		IsVerified:       IsVerified,
		RegisteredClaims: claims,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, customClaims)
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-Login - Error while signing token")
		return nil, err
	}

	response := dto.LoginResponse{
		AccessToken:     tokenString,
		CompanyName:     company.Name,
		Id:              user.Id,
		Ulid:            user.Ulid,
		Email:           user.Email,
		FirstName:       user.FirstName,
		LastName:        user.LastName,
		EmailVerifiedAt: user.EmailVerifiedAt,
	}

	return &response, nil
}
