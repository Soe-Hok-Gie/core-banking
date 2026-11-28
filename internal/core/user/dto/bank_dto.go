package dto

import "time"

type RegisterAccount struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	RoleID   int64  `json:"role_id"`
}

type AccountResponse struct {
	UserID        int64     `json:"user_id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	AccountNumber string    `json:"account_number"`
	Balance       float64   `json:"balance"`
	CreatedAt     time.Time `json:"created_at"`
}

type TopUpResponse struct {
	ReferenceID string  `json:"reference_id"`
	AccountID   int64   `json:"account_id"`
	Amount      float64 `json:"amount"`
	NewBalance  float64 `json:"new_balance"`
	Message     string  `json:"message"`
}
