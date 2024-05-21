package jwthandler

import (
	"codebase-app/internal/infrastructure"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog/log"
)

type CustomClaims struct {
	UserId     string `json:"user_id"`
	IsVerified bool   `json:"is_verified"`
	jwt.RegisteredClaims
}

func GenerateTokenString(userId string) (string, error) {
	claims := CustomClaims{
		UserId: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user",
			Issuer:    "codebase-app",
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(time.Hour * 24)),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			NotBefore: jwt.NewNumericDate(time.Now().UTC()),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims).SignedString(infrastructure.Envs.Guard.JwtPrivateKey)
	if err != nil {
		log.Error().Err(err).Msg("jwthandler::GenerateTokenString - Error while signing token")
		return "", err
	}

	return token, nil
}

func ParseTokenString(tokenString string) (*CustomClaims, error) {
	claims := &CustomClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(infrastructure.Envs.Guard.JwtPrivateKey), nil
	})
	if err != nil {
		log.Error().Err(err).Msg("jwthandler::ParseTokenString - Error while parsing token")
		return nil, err
	}

	if !token.Valid {
		log.Error().Msg("jwthandler::ParseTokenString - Invalid token")
		return nil, err
	}

	return claims, nil
}
