package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/repository"
)

type paymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *paymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) GetPayments(
	ctx context.Context,
	params repository.PaymentFilter,
) ([]entity.Payment, error) {

	orderBy, err := parseSort(params.Sort)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, merchant, status, amount, created_at, updated_at
		FROM payments
	`

	var conditions []string
	var args []any

	if params.ID != nil {
		conditions = append(conditions, "id = ?")
		args = append(args, *params.ID)
	}

	if params.Status != nil {
		conditions = append(conditions, "status = ?")
		args = append(args, *params.Status)
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY " + orderBy

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query payments: %w", err)
	}
	defer rows.Close()

	var payments []entity.Payment

	for rows.Next() {
		var p entity.Payment

		if err := rows.Scan(
			&p.ID,
			&p.Merchant,
			&p.Status,
			&p.Amount,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}

		payments = append(payments, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return payments, nil
}

func (r *paymentRepository) ReviewPayment(
	ctx context.Context,
	id string,
) (entity.Payment, error) {

	query := `
		UPDATE payments
		SET status = 'completed',
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
		  AND status = 'processing' OR status = 'failed'
		RETURNING id, merchant, status, amount, created_at, updated_at;
	`

	var p entity.Payment

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID,
		&p.Merchant,
		&p.Status,
		&p.Amount,
		&p.CreatedAt,
		&p.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return entity.Payment{}, fmt.Errorf("payment not found or not in processing state")
		}
		return entity.Payment{}, fmt.Errorf("review payment: %w", err)
	}

	return p, nil
}

func parseSort(sort *string) (string, error) {
	if sort == nil || *sort == "" {
		return "created_at DESC, id DESC", nil // default
	}

	allowedFields := map[string]string{
		"created_at": "created_at",
		"amount":     "amount",
		"id":         "id",
	}

	parts := strings.Split(*sort, ",")
	var orders []string

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		direction := "ASC"
		field := part

		if strings.HasPrefix(part, "-") {
			direction = "DESC"
			field = strings.TrimPrefix(part, "-")
		}

		dbField, ok := allowedFields[field]
		if !ok {
			return "", fmt.Errorf("invalid sort field: %s", field)
		}

		orders = append(orders, fmt.Sprintf("%s %s", dbField, direction))
	}

	if len(orders) == 0 {
		return "created_at DESC, id DESC", nil
	}

	return strings.Join(orders, ", "), nil
}
