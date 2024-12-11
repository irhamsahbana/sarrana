package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/payment/ports"

	"github.com/jmoiron/sqlx"
)

var _ ports.PaymentRepository = &paymentRepo{}

type paymentRepo struct {
	db *sqlx.DB
}

func NewPaymentRepository() *paymentRepo {
	return &paymentRepo{
		db: adapter.Adapters.CrownersPostgres,
	}
}
