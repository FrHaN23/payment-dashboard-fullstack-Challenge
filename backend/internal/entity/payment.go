package entity

import "time"

type Payment struct {
	ID        string    `json:"id,omitempty"`
	Amount    string    `json:"amount,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Merchant  string    `json:"merchant,omitempty"`
	Status    string    `json:"status,omitempty"`
}
