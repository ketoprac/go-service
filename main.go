package main

import (
	"log"
	"net/http"

	"go-service/handler"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handler.HealthHandler)
	mux.HandleFunc("/jobs", handler.JobsHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("Server running on :8080")
	err := server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}