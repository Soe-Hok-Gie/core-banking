package controller

import (
	"core-banking/internal/core/user/domain"
	"core-banking/internal/core/user/dto"
	"core-banking/internal/core/user/service"
	"encoding/json"
	"errors"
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

	// Panggil service
	res, err := controller.ledgerservice.TopUp(request.Context(), req)
	if err != nil {
		writer.Header().Set("content-type", "application/json")
		switch {
		case errors.Is(err, service.ErrInvalidAmount), errors.Is(err, service.ErrInvalidAccount):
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
				Status: "internal servel error",
				Data:   "500",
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
