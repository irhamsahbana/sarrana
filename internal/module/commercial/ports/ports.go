package ports

import (
	"codebase-app/internal/module/commercial/entity"
	"context"
)

type CommercialRepository interface {
	RegisterCommercial(ctx context.Context, req *entity.RegisterCommercialReq) (entity.RegisterCommercialResult, error)
	GetCommercialServices(ctx context.Context) ([]entity.CommercialService, error)
	GetCommercialProfile(ctx context.Context, userId string) (entity.CommercialProfile, error)
	UpdateCommercialProfile(ctx context.Context, req *entity.UpdateCommProfileReq) error

	PublishEmailVerification(ctx context.Context, email, token string) error
}

type CommercialService interface {
	RegisterCommercial(ctx context.Context, req *entity.RegisterCommercialReq) error
	GetCommercialServices(ctx context.Context) ([]entity.CommercialService, error)
	GetCommercialProfile(ctx context.Context, userId string) (entity.CommercialProfile, error)
	UpdateCommercialProfile(ctx context.Context, req *entity.UpdateCommProfileReq) error
}
