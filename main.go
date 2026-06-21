package main

import (
	"log"
	"net/http"
	"time"

	"quote-api/app"
)

func main() {
	http.HandleFunc("/health", app.HealthHandler)
	http.HandleFunc("/quote", app.QuoteHandler)

	server := &http.Server{
		Addr:         ":8080",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	log.Println("Server starting on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
