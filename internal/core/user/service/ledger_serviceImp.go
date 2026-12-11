package service

import (
	"context"
	"core-banking/internal/core/user/domain"
	"core-banking/internal/core/user/dto"
	"core-banking/internal/core/user/repository"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

type LedgerServiceImp struct {
	ledgerRepository repository.LedgerRepository
	DB               *sql.DB
}

func NewLedgerService(ledgerRepository repository.LedgerRepository,
	DB *sql.DB) LedgerService {
	return &LedgerServiceImp{ledgerRepository: ledgerRepository,
		DB: DB}
}

// Error Global
var (
	ErrInvalidAmount  = errors.New("Nominal top-up = 10000")
	ErrInvalidAccount = errors.New("Account_id tidak valid")
	ErrDuplicateRef   = errors.New("Duplikat Ref")
)

// Generate Reference
func generateReferenceID(prefix string) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	timestamp := time.Now().Format("20060102150405")
	return fmt.Sprintf("%s-%s-%s", prefix, timestamp, hex.EncodeToString(b))
}

func (service *LedgerServiceImp) TopUp(ctx context.Context, req domain.TopUpRequest) (*dto.TopUpResponse, error) {

	if req.AccountID == 0 {
		return nil, ErrInvalidAccount
	}
	if req.Amount < 10000 {
		return nil, ErrInvalidAmount
	}
	if req.ReferenceID == "" {
		req.ReferenceID = generateReferenceID("TOPUP")
	}
	if req.Description == "" {
		req.Description = "TOPUP Saldo"
	}
	//transaksi brankas
	tx, err := service.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	newBalance, err := service.ledgerRepository.TopUp(ctx, tx, req)
	if err != nil {
		return nil, err
	}

	//Required: Simpan transaksi secara permanen.
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &dto.TopUpResponse{
		ReferenceID: req.ReferenceID,
		AccountID:   req.AccountID,
		Amount:      req.Amount,
		NewBalance:  newBalance,
		Message:     "top-up success",
	}, nil
}
