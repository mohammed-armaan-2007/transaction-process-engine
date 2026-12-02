package main

import (
	"log"
	"net/http"
	"time"

	"go-transaction-engine/engine"
)

func main() {
	store := engine.NewMemoryStore()
	txEngine := engine.NewEngine(store)
	handler := engine.NewHandler(txEngine, store)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Transaction Processing Engine listening on http://localhost:8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
