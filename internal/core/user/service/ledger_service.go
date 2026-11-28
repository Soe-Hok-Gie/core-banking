package service

import (
	"context"
	"core-banking/internal/core/user/domain"
	"core-banking/internal/core/user/dto"
)

type LedgerService interface {
	TopUp(ctx context.Context, req domain.TopUpRequest) (*dto.TopUpResponse, error)
}
