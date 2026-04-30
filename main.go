package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"go-service/handler"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := fmt.Sprintf(":%s", port)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", handler.HealthHandler)
	mux.HandleFunc("/jobs", handler.JobsHandler)

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	log.Printf("Server running on %s", addr)
	err := server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}