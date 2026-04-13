package repository

import (
	"context"
	"database/sql"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
)

type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

type PaymentFilter struct {
	ID     *string
	Status *string
	Sort   *string
}

type PaymentRepository interface {
	GetPayments(ctx context.Context, params PaymentFilter) ([]entity.Payment, error)
	ReviewPayment(ctx context.Context, id string) (entity.Payment, error)
}
