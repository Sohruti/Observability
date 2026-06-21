package app

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
)

var quotes = []string{
	"The best way to predict the future is to invent it.",
	"Simplicity is the ultimate sophistication.",
	"Code is like humor. When you have to explain it, it's bad.",
	"First, solve the problem. Then, write the code.",
	"Talk is cheap. Show me the code.",
	"Programs must be written for people to read, and only incidentally for machines to execute.",
	"Any fool can write code that a computer can understand. Good programmers write code that humans can understand.",
	"In the middle of difficulty lies opportunity.",
	"Stay hungry, stay foolish.",
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "ok"}); err != nil {
		log.Printf("Error encoding health response: %v", err)
	}
}

func QuoteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if len(quotes) == 0 {
		http.Error(w, "No quotes available", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	quote := quotes[rand.Intn(len(quotes))]
	if err := json.NewEncoder(w).Encode(map[string]string{"quote": quote}); err != nil {
		log.Printf("Error encoding quote response: %v", err)
	}
}
