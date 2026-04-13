package usecase

import (
	"context"
	"database/sql"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/repository"
)

type PaymentUsecase interface {
	GetAllPayments(ctx context.Context, params repository.PaymentFilter) ([]entity.Payment, error)
}

type paymentUsecase struct {
	db   *sql.DB
	repo repository.PaymentRepository
}

func NewPaymentUsecase(
	db *sql.DB,
	r repository.PaymentRepository,
) PaymentUsecase {
	return &paymentUsecase{
		db:   db,
		repo: r,
	}
}

func (s *paymentUsecase) GetAllPayments(ctx context.Context, params repository.PaymentFilter) ([]entity.Payment, error) {
	result, err := s.repo.GetPayments(ctx, params)
	if err != nil {
		return nil, err
	}

	return result, nil
}
