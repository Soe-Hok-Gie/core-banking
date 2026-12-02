package main

import (
	"core-banking/internal/core/user/controller"
	"core-banking/internal/core/user/repository"
	"core-banking/internal/core/user/service"
	"core-banking/internal/fondation"
	"core-banking/middleware"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	cfg := fondation.Load()
	db := fondation.NewDB(cfg.DB)
	defer db.Close()

	userRepository := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepository, db)
	userService := service.NewUserService(userRepository)
	userController := controller.NewUserController(authService, userService)

	//BankRouting
	userRepository = repository.NewUserRepository(db) //kerena sama acuan variabelnya, maka gunakan = bukan :=
	accountRepository := repository.NewAccountRepository(db)
	bankService := service.NewBankService(userRepository, accountRepository, db)
	bankController := controller.NewBankController(bankService)

	//LedgerRouting
	ledgerRepository := repository.NewLedgerRepository(db)
	ledgerService := service.NewLedgerService(ledgerRepository, db)
	ledgerController := controller.NewLedgerController(ledgerService)

	r := mux.NewRouter()
	r.HandleFunc("/auth/register", userController.Register).Methods("POST")
	r.HandleFunc("/auth/login", userController.Login).Methods("POST")

	r.HandleFunc("/auth/accountregister", bankController.RegisterAndOpenAccount).Methods("POST")

	JWTMiddleware := middleware.JWTMiddleware()
	r.Handle("/auth/login/profile", JWTMiddleware(http.HandlerFunc(userController.Profile))).Methods("GET")

	// Tambahkan route baru untuk buka rekening user yang sudah login
	r.Handle("/accounts", JWTMiddleware(http.HandlerFunc(bankController.CreateAdditionalAccount))).Methods("POST")

	//route LedgerRouting (Top-up)
	r.Handle("/auth/login/transaction/topup", JWTMiddleware(http.HandlerFunc(ledgerController.TopUp))).Methods("POST")

	// serverAddress := ":" + cfg.App.Port
	// fmt.Println("Server Go berjalan di port", serverAddress)

	// // Menambahkan contoh endpoint agar server bisa diakses
	// r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	// 	fmt.Fprint(w, "Core Banking API is running")
	// })

	// log.Fatal(http.ListenAndServe(serverAddress, r))

	fmt.Println("Database Connected")
	serverAddress := ":" + cfg.App.Port
	fmt.Println("server go berjalan", serverAddress)
	log.Fatal(http.ListenAndServe(serverAddress, r))
}
