package service

import (
	"context"
	"core-banking/internal/core/user/dto"
)

type BankService interface {
	RegisterAndOpenAccount(ctx context.Context, input dto.RegisterAccount) (dto.AccountResponse, error)
}
