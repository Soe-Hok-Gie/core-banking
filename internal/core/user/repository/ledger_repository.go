package repository

import (
	"context"
	"core-banking/internal/core/user/domain"
	"database/sql"
)

type LedgerRepository interface {
	TopUp(ctx context.Context, tx *sql.Tx, req domain.TopUpRequest) (float64, error)
}
