package service

import (
	"context"
	"core-banking/internal/core/user/domain"
	"core-banking/internal/core/user/dto"
	"core-banking/internal/core/user/repository"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type BankServiceImp struct {
	userRepository    repository.UserRepository
	accountRepository repository.AccountRepository
	DB                *sql.DB
}

func NewBankService(
	userRepository repository.UserRepository,
	accountRepository repository.AccountRepository,
	DB *sql.DB,
) BankService {
	return &BankServiceImp{userRepository: userRepository,
		accountRepository: accountRepository,
		DB:                DB}
}

// func (service *BankServiceImp) RegisterAndOpenAccount(ctx context.Context, input dto.RegisterAccount) error {
// 	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
// 	if err != nil {
// 		return err
// 	}

// 	hashedPasswordStr := string(hashedPassword)

// 	//generate account number
// 	accNumber := strconv.Itoa(1000000000 + rand.Intn(9000000000))

// 	//prosedur brankas
// 	tx, err := service.DB.BeginTx(ctx, nil)
// 	if err != nil {
// 		return err
// 	}
// 	defer tx.Rollback()

// 	//save user
// 	newUser := domain.User{Name: input.Name, Email: input.Email, Password: hashedPasswordStr}
// 	saveUser, err := service.userRepository.Insert(ctx, tx, newUser)
// 	if err != nil {
// 		return err
// 	}

// }

func (service *BankServiceImp) RegisterAndOpenAccount(ctx context.Context, input dto.RegisterAccount) (dto.AccountResponse, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.AccountResponse{}, err
	}

	hashedPasswordStr := string(hashedPassword)

	// Generate nomor rekening otomatis
	accNumber := strconv.Itoa(1000000000 + rand.Intn(9000000000))

	//transaksi brankas
	tx, err := service.DB.BeginTx(ctx, nil)
	if err != nil {
		return dto.AccountResponse{}, err
	}
	defer tx.Rollback()

	// Save user ke database lewat repository
	now := time.Now()
	newUser := domain.User{
		Name:      input.Name,
		Email:     input.Email,
		Password:  hashedPasswordStr,
		Status:    "ACTIVE",
		RoleID:    input.RoleID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	savedUser, err := service.userRepository.Insert(ctx, tx, newUser)
	if err != nil {
		return dto.AccountResponse{}, err // FIX: Hanya return err
	}

	//  Simpan Data Akun Bank menggunakan AccountRepository baru
	newAccount := domain.Account{
		UserID:        savedUser.ID,
		AccountNumber: accNumber,
		Balance:       0.0, //saldo awal
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	_, err = service.accountRepository.CreateAccount(ctx, tx, newAccount)
	if err != nil {
		return dto.AccountResponse{}, fmt.Errorf("gagal membuka rekening akun: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return dto.AccountResponse{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// 2. Petakan hasilnya ke DTO Response untuk dikembalikan ke Controller
	accountResponse := dto.AccountResponse{
		UserID:        savedUser.ID,
		Name:          savedUser.Name,
		Email:         savedUser.Email,
		AccountNumber: accNumber,
		Balance:       0.0,
		CreatedAt:     newAccount.CreatedAt,
	}
	return accountResponse, nil
}

func (service *BankServiceImp) CreateAccountForExistingUser(ctx context.Context, UserID int64) (dto.AccountResponse, error) {
	existingUser, err := service.userRepository.GetById(ctx, UserID)
	if err != nil {
		return dto.AccountResponse{}, err
	}

	if existingUser.Status != "active" {
		return dto.AccountResponse{}, errors.New("akun user tidak aktif, tidak dapat membuka rekening baru")
	}

	now := time.Now()
	accNumber := fmt.Sprintf("%010d", rand.Intn(10000000000))

	newAccount := domain.Account{
		UserID:        existingUser.ID,
		AccountNumber: accNumber,
		Balance:       0.0,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	saveAccount, err := service.accountRepository.CreateAccount(ctx, nil, newAccount)
	if err != nil {
		return dto.AccountResponse{}, err
	}

	return dto.AccountResponse{
		UserID:        existingUser.ID,
		Name:          existingUser.Name,
		Email:         existingUser.Email,
		AccountNumber: saveAccount.AccountNumber,
		Balance:       saveAccount.Balance,
		CreatedAt:     saveAccount.CreatedAt,
	}, nil

}
