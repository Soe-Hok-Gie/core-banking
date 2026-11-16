package repository

import (
	"context"
	"core-banking/internal/core/user/domain"
	"database/sql"
)

type AccountRepository interface {
	CreateAccount(ctx context.Context, tx *sql.Tx, account domain.Account) (domain.Account, error)
}
