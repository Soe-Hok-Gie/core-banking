package controller

import (
	"core-banking/internal/core/user/domain"
	"core-banking/internal/core/user/dto"
	"core-banking/internal/core/user/service"
	"core-banking/middleware"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type LedgerControllerImp struct {
	ledgerservice service.LedgerService
}

func NewLedgerController(ledgerservice service.LedgerService) LedgerController {
	return &LedgerControllerImp{ledgerservice: ledgerservice}
}

func (controller *LedgerControllerImp) TopUp(writer http.ResponseWriter, request *http.Request) {

	// Pastikan method adalah POST
	if request.Method != http.MethodPost {
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(writer).Encode(dto.Response{
			Code:   http.StatusMethodNotAllowed,
			Status: "Method Not Allowed",
			Data:   "Method tidak diizinkan",
		})
		return
	}

	// Decode body JSON
	var req domain.TopUpRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(writer).Encode(dto.Response{
			Code:   http.StatusBadRequest,
			Status: "Bad Request",
			Data:   "Data Salah",
		})
		return
	}

	ctx := request.Context()
	userID, ok := ctx.Value(middleware.UserIDKey).(int64)
	if !ok {
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(writer).Encode(dto.Response{
			Code:   http.StatusUnauthorized,
			Status: "Unauthorized",
			Data:   "User tidak terautentikasi",
		})
		return
	}
	// Masukkan userID asli dari token ke dalam struct request
	req.UserID = userID

	fmt.Println("========== TOPUP DEBUG ==========")
	fmt.Println("JWT UserID:", userID)
	fmt.Println("Request AccountID:", req.AccountID)
	fmt.Println("Request Amount:", req.Amount)
	fmt.Println("=================================")

	res, err := controller.ledgerservice.TopUp(ctx, req)
	if err != nil {
		fmt.Println("TOPUP ERROR:", err)

		writer.Header().Set("content-type", "application/json")
		switch {
		case errors.Is(err, service.ErrInvalidAmount):
			writer.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(writer).Encode(dto.Response{
				Code:   http.StatusBadRequest,
				Status: "Bad Request",
				Data:   err.Error(),
			})
		case errors.Is(err, service.ErrInvalidAccount):
			writer.WriteHeader(http.StatusNotFound)
			json.NewEncoder(writer).Encode(dto.Response{
				Code:   http.StatusNotFound,
				Status: "Not Found",
				Data:   err.Error(),
			})
		case errors.Is(err, service.ErrDuplicateRef):
			writer.WriteHeader(http.StatusConflict)
			json.NewEncoder(writer).Encode(dto.Response{
				Code:   http.StatusConflict,
				Status: "Conflict",
				Data:   err.Error(),
			})
		default:
			writer.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(writer).Encode(dto.Response{
				Code:   http.StatusInternalServerError,
				Status: "Internal Server Error",
				Data:   "Terjadi kesalahan pada server",
			})
		}
		return
	}

	writer.Header().Set("content-type", "application/json")
	writer.WriteHeader(http.StatusOK)
	json.NewEncoder(writer).Encode(dto.Response{
		Code:   http.StatusOK,
		Status: "oke",
		Data:   res,
	})
}
