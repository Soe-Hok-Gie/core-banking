package controller

import "net/http"

type BankController interface {
	RegisterAndOpenAccount(writer http.ResponseWriter, request *http.Request)
	CreateAdditionalAccount(writer http.ResponseWriter, request *http.Request)
}
