package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Message represents a simple JSON response structure
type DefaultMessage struct {
	Result     string `json:"result"`
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
}

func main() {
	initHandler()
	http.HandleFunc("/ping", ping)

	// Configure the server
	port := ":8080"
	fmt.Printf("Server starting on port: %s\n", port)

	// Start the server
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func ping(w http.ResponseWriter, r *http.Request) {
	response := DefaultMessage{
		Result:     "success",
		StatusCode: http.StatusOK,
		Message:    "pong",
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}
