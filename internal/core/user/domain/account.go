package domain

import "time"

type Account struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	AccountNumber string    `json:"account_number"`
	Balance       float64   `json:"balance"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type TopUpRequest struct {
	UserID      int64   `json:"user_id"`
	AccountID   int64   `json:"account_id"`
	Amount      float64 `json:"amount"`
	ReferenceID string  `json:"reference_id"`
	Description string  `json:"description"`
}
