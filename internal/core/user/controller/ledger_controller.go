package controller

import "net/http"

type LedgerController interface {
	TopUp(writer http.ResponseWriter, request *http.Request)
}
