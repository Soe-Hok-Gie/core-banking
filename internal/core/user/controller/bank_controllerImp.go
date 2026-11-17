package controller

import (
	"core-banking/internal/core/user/dto"
	"core-banking/internal/core/user/service"
	"core-banking/middleware"
	"encoding/json"
	"net/http"
)

type BankControllerImp struct {
	bankservice service.BankService
}

func NewBankController(bankservice service.BankService) BankController {
	return &BankControllerImp{bankservice: bankservice}
}

func (controller *BankControllerImp) RegisterAndOpenAccount(writer http.ResponseWriter, request *http.Request) {
	ctx := request.Context()

	var req dto.RegisterAccount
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
	user, err := controller.bankservice.RegisterAndOpenAccount(ctx, req)
	if err != nil {
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(writer).Encode(dto.Response{
			Code:   http.StatusInternalServerError,
			Status: "internal servel error",
			Data:   "500",
		})
		return
	}

	writer.Header().Set("content-type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	json.NewEncoder(writer).Encode(dto.Response{
		Code:   http.StatusCreated,
		Status: "oke",
		Data:   user,
	})
}

func (controller *BankControllerImp) CreateAdditionalAccount(writer http.ResponseWriter, request *http.Request) {

	ctx := request.Context()
	userID, ok := request.Context().Value(middleware.UserIDKey).(int64)

	// Bungkus userID ke dalam struct DTO
	req := dto.CreateAdditionalAccountRequest{
		UserID: userID,
	}
	if !ok {
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(writer).Encode(dto.Response{
			Code:   http.StatusUnauthorized,
			Status: "unauthorized",
			Data:   nil,
		})
		return
	}
	user, err := controller.bankservice.CreateAccountForExistingUser(ctx, req)
	if err != nil {
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(writer).Encode(dto.Response{
			Code:   http.StatusInternalServerError,
			Status: "server error",
			Data:   "500",
		})
		return
	}

	writer.Header().Set("content-type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	json.NewEncoder(writer).Encode(dto.Response{
		Code:   http.StatusCreated,
		Status: "201",
		Data:   user,
	})
}
