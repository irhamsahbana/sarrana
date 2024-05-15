package authsrv

import (
	"codebase-app/internal/core/ports"
	"codebase-app/internal/infrastructure"
)

type AuthService struct {
	repo      ports.AuthRepository
	eventRepo ports.EventRepository
	jwtSecret []byte
}

func NewAuthService(r ports.AuthRepository, e ports.EventRepository) ports.AuthService {
	return &AuthService{
		repo:      r,
		eventRepo: e,
		jwtSecret: []byte(infrastructure.Envs.Guard.JwtPrivateKey),
	}
}
