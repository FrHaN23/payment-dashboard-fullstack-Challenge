package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/repository"
	"github.com/durianpay/fullstack-boilerplate/internal/module/payment/usecase"
	"github.com/durianpay/fullstack-boilerplate/internal/openapigen"
	"github.com/durianpay/fullstack-boilerplate/internal/transport"
)

type PaymentHandler struct {
	paymentUC usecase.PaymentUsecase
}

func NewPaymentHandler(paymentUC usecase.PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{
		paymentUC: paymentUC,
	}
}

func (a *PaymentHandler) GetDashboardV1Payments(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	filter := mapToPaymentFilter(query)

	payments, err := a.paymentUC.GetAllPayments(r.Context(), filter)
	if err != nil {
		log.Print(err)
		transport.WriteError(w, err)
		return
	}

	resp := mapToOpenAPIPayments(payments)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(openapigen.PaymentListResponse{
		Payments: &resp,
	})
	if err != nil {
		transport.WriteAppError(w, entity.ErrorInternal("internal server error"))
		return
	}
}

func mapToOpenAPIPayments(src []entity.Payment) []openapigen.Payment {
	var result []openapigen.Payment

	for _, p := range src {
		id := p.ID
		merchant := p.Merchant
		status := p.Status
		amount := fmt.Sprintf("%v", p.Amount)
		createdAt := p.CreatedAt

		result = append(result, openapigen.Payment{
			Id:        &id,
			Merchant:  &merchant,
			Status:    &status,
			Amount:    &amount,
			CreatedAt: &createdAt,
		})
	}

	return result
}

func mapToPaymentFilter(q url.Values) repository.PaymentFilter {
	var filter repository.PaymentFilter

	// ID
	if id := q.Get("id"); id != "" {
		filter.ID = &id
	}

	// Status
	if status := q.Get("status"); status != "" {
		filter.Status = &status
	}

	// Sort
	if sort := q.Get("sort"); sort != "" {
		filter.Sort = &sort
	}

	return filter
}
