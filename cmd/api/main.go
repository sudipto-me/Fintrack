package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	account "example.com/fintrack/internal/accounts"
	transaction "example.com/fintrack/internal/transactions"
)

const port = ":8080"

type healthResponse struct {
	Status string `json:"status"`
}

func healthGetTimeOut(name string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(name)
	if value == "" {
		return defaultValue
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		log.Printf("invalid %s=%q, using default %s", name, value, defaultValue)
		return defaultValue
	}

	return duration
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	//setting up only http method get.
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	//setting up content type application/json
	w.Header().Set("Content-Type", "application/json")

	//send the request header ok
	w.WriteHeader(http.StatusOK)

	// send the response
	json.NewEncoder(w).Encode(healthResponse{Status: "ok"})
}

func main() {
	//this is a router and it will decide which url will handle which function.
	router := http.NewServeMux()
	router.HandleFunc("/health", healthHandler)

	accountStore := account.NewStore()
	accountHandler := account.NewHandler(accountStore)
	router.HandleFunc("POST /api/v1/accounts", accountHandler.CreateAccount)
	router.HandleFunc("GET /api/v1/accounts", accountHandler.GetAccountList)
	router.HandleFunc("GET /api/v1/accounts/{id}", accountHandler.GetAccountByID)
	router.HandleFunc("PATCH /api/v1/accounts/{id}", accountHandler.UpdateAccount)
	router.HandleFunc("DELETE /api/v1/accounts/{id}", accountHandler.ArchiveAccount)

	transactionStore := transaction.NewStore()
	transactionHandler := transaction.NewHandler(transactionStore, accountStore)
	router.HandleFunc("POST /api/v1/transactions", transactionHandler.CreateTransaction)
	router.HandleFunc("GET /api/v1/transactions", transactionHandler.GetTransactionList)
	router.HandleFunc("GET /api/v1/transactions/{id}", transactionHandler.GetTransactionByID)

	router.HandleFunc("GET /api/v1/accounts/{id}/balance", transactionHandler.GetAccountBalance)

	// this is a server
	server := &http.Server{
		Addr:    port,
		Handler: router,

		ReadTimeout:  healthGetTimeOut("READ_TIMEOUT", 5*time.Second),
		WriteTimeout: healthGetTimeOut("WRITE_TIMEOUT", 10*time.Second),
		IdleTimeout:  healthGetTimeOut("IDLE_TIMEOUT", 60*time.Second),
	}

	log.Printf("Server is running at http://localhost%s", port)
	log.Printf("Timeouts: read=%s write=%s idle=%s", server.ReadTimeout, server.WriteTimeout, server.IdleTimeout)

	log.Fatal(server.ListenAndServe())

}
