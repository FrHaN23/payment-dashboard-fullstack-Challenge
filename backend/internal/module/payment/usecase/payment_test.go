package usecase_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/repository"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/usecase"
)

type mockPaymentRepo struct {
	result []entity.Payment
	single entity.Payment
	err    error
}

func (m *mockPaymentRepo) GetPayments(
	ctx context.Context,
	params repository.PaymentFilter,
) ([]entity.Payment, error) {
	return m.result, m.err
}

func (m *mockPaymentRepo) ReviewPayment(
	ctx context.Context,
	id string,
) (entity.Payment, error) {
	return m.single, m.err
}

func TestPaymentUsecase_GetAllPayments_Success(t *testing.T) {
	repo := &mockPaymentRepo{
		result: []entity.Payment{
			{ID: "1"},
			{ID: "2"},
		},
	}

	db, _ := sql.Open("sqlite3", ":memory:")
	uc := usecase.NewPaymentUsecase(db, repo)

	res, err := uc.GetAllPayments(context.Background(), repository.PaymentFilter{})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(res) != 2 {
		t.Fatalf("expected 2 payments, got %d", len(res))
	}
}

func TestPaymentUsecase_GetAllPayments_Error(t *testing.T) {
	repo := &mockPaymentRepo{
		err: fmt.Errorf("db error"),
	}

	db, _ := sql.Open("sqlite3", ":memory:")
	uc := usecase.NewPaymentUsecase(db, repo)

	_, err := uc.GetAllPayments(context.Background(), repository.PaymentFilter{})

	if err == nil {
		t.Fatal("expected error")
	}
}
