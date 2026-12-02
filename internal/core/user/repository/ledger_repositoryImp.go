package repository

import (
	"context"
	"core-banking/internal/core/user/domain"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type LedgerRepositoryImp struct {
	DB *sql.DB
}

func NewLedgerRepository(DB *sql.DB) LedgerRepository {
	return &LedgerRepositoryImp{DB: DB}

}

func (repository *LedgerRepositoryImp) TopUp(ctx context.Context, tx *sql.Tx, req domain.TopUpRequest) (float64, error) {

	if req.Amount <= 0 {
		return 0, errors.New("nominal top up harus lebih dari 0")
	}

	var (
		accountID      int64
		currentBalance float64
	)

	// 1. Lock rekening berdasarkan nomor rekening dan user
	scriptLock := `
        SELECT id, balance
        FROM accounts
        WHERE account_number = ?
        AND user_id = ?
        FOR UPDATE
    `

	err := tx.QueryRowContext(
		ctx,
		scriptLock,
		req.AccountID,
		req.UserID,
	).Scan(&accountID, &currentBalance)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errors.New("account not found")
		}
		return 0, fmt.Errorf("failed lock account: %w", err)
	}

	// 2. Insert ledger
	scriptLedger := `
        INSERT INTO ledger_entries
        (account_id, transaction_type, amount, reference_id, description)
        VALUES (?, 'CREDIT', ?, ?, ?)
    `

	_, err = tx.ExecContext(
		ctx,
		scriptLedger,
		accountID,
		req.Amount,
		req.ReferenceID,
		req.Description,
	)

	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			return 0, errors.New("duplikat entry")
		}
		return 0, fmt.Errorf("failed insert ledger: %w", err)
	}

	// 3. Hitung saldo baru
	newBalance := currentBalance + req.Amount

	// 4. Update saldo rekening
	scriptUpdateAcc := `
        UPDATE accounts
        SET balance = ?
        WHERE id = ?
    `

	result, err := tx.ExecContext(
		ctx,
		scriptUpdateAcc,
		newBalance,
		accountID,
	)

	if err != nil {
		return 0, fmt.Errorf("failed update saldo account: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	if rowsAffected == 0 {
		return 0, errors.New("account tidak ditemukan saat update")
	}

	return newBalance, nil
}
