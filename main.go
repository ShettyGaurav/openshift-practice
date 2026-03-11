package main

import (
	"fmt"
	"net/http"
)

func main() {
	// 1. Define your route handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello! You've requested: %s\n", r.URL.Path)
	})

	http.HandleFunc("/hey", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hey %s\n", r.URL.Path)
	})

	// 2. Start the server
	fmt.Println("Server starting on :8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("Server failed: %s\n", err)
	}
}