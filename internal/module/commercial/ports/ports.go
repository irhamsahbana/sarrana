package ports

import (
	"codebase-app/internal/module/commercial/entity"
	"context"
)

type CommercialRepository interface {
	RegisterCommercial(ctx context.Context, req *entity.RegisterCommercialReq) error
	GetCommercialServices(ctx context.Context) ([]entity.CommercialService, error)
}

type CommercialService interface {
	RegisterCommercial(ctx context.Context, req *entity.RegisterCommercialReq) error
	GetCommercialServices(ctx context.Context) ([]entity.CommercialService, error)
}
