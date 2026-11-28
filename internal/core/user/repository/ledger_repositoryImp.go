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

	// 1. Validasi dasar untuk mencegah nominal negatif atau nol
	if req.Amount <= 0 {
		return 0, errors.New("nominal top up > 0")
	}

	tx, err := repository.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback()

	var CurrentBalance float64
	scriptLock := "SELECT balance FROM accounts WHERE id=? FOR UPDATE"
	err = tx.QueryRowContext(ctx, scriptLock, req.AccountID).Scan(&CurrentBalance)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errors.New("account not found")
		}
		return 0, fmt.Errorf("failed lock account:,%w", err)
	}

	scriptLedger := "INSERT INTO ledger_entries (account_id,transaction_type, amount, reference_id, description) VALUES(?,'CREDIT',?,?,?)"
	_, err = tx.ExecContext(ctx, scriptLedger, req.AccountID, req.Amount, req.ReferenceID, req.Description)
	if err != nil {
		// Cek jika error disebabkan oleh duplicate entry pada reference_id
		if strings.Contains(err.Error(), "Duplicate entry") {
			return 0, errors.New("duplikat entry")
		}
		return 0, fmt.Errorf("failed insert ke ledger: %w", err)
	}

	// Hitung saldo baru & update tabel accounts
	newBalance := CurrentBalance + req.Amount
	scriptUpdateAcc := "UPDATE accounts SET balance=? WHERE id =?"
	_, err = tx.ExecContext(ctx, scriptUpdateAcc, newBalance, req.AccountID)
	if err != nil {
		return 0, fmt.Errorf("failed update saldo account: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("gagal commit transaksi: %w", err)
	}

	return newBalance, nil
}
