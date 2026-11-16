package repository

import (
	"context"
	"core-banking/internal/core/user/domain"
	"database/sql"
)

type UserRepository interface {
	Insert(ctx context.Context, tx *sql.Tx, user domain.User) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	GetById(ctx context.Context, userID int64) (domain.User, error)
}
