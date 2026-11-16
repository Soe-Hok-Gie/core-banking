package repository

import (
	"context"
	"core-banking/internal/core/user/domain"
	"database/sql"
	"fmt"
	"log"
)

type AccountRepositoryImp struct {
	DB *sql.DB
}

func NewAccountRepository(DB *sql.DB) AccountRepository {
	return &AccountRepositoryImp{DB: DB}
}

func (repository *AccountRepositoryImp) CreateAccount(ctx context.Context, tx *sql.Tx, account domain.Account) (domain.Account, error) {
	script := "INSERT into accounts (user_id, account_number, balance, created_at, updated_at) VALUES (?,?,?,?,?)"

	var err error
	var result sql.Result

	if tx != nil {
		result, err = tx.ExecContext(ctx, script, account.UserID, account.AccountNumber, account.Balance, account.CreatedAt, account.UpdatedAt)
	} else {
		if repository.DB == nil {
			return domain.Account{}, fmt.Errorf("database connection is nil")
		}
		result, err = repository.DB.ExecContext(ctx, script, account.UserID, account.AccountNumber, account.Balance, account.CreatedAt, account.UpdatedAt)
	}
	if err != nil {
		log.Println("[database error] gagal insert", err.Error())
		return domain.Account{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return account, nil
	}
	account.ID = id
	return account, nil

}
