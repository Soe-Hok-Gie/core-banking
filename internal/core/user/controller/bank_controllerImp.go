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
			Data:   "Input Salah",
		})
		return
	}
	user, err := controller.bankservice.RegisterAndOpenAccount(ctx, req)
	if err != nil {
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(writer).Encode(dto.Response{
			Code:   http.StatusInternalServerError,
			Status: "Internal Server Error",
			Data:   "Server Error",
		})
		return
	}

	writer.Header().Set("content-type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	json.NewEncoder(writer).Encode(dto.Response{
		Code:   http.StatusCreated,
		Status: "OK",
		Data:   user,
	})
}

func (controller *BankControllerImp) CreateAdditionalAccount(writer http.ResponseWriter, request *http.Request) {

	ctx := request.Context()
	userID, ok := request.Context().Value(middleware.UserIDKey).(int64)

	if !ok {
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(writer).Encode(dto.Response{
			Code:   http.StatusUnauthorized,
			Status: "Unauthorized",
			Data:   nil,
		})
		return
	}
	user, err := controller.bankservice.CreateAccountForExistingUser(ctx, userID)
	if err != nil {
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(writer).Encode(dto.Response{
			Code:   http.StatusInternalServerError,
			Status: "Internal Server Error",
			Data:   "Server Error",
		})
		return
	}

	writer.Header().Set("content-type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	json.NewEncoder(writer).Encode(dto.Response{
		Code:   http.StatusCreated,
		Status: "Created",
		Data:   user,
	})
}
