package main

import (
	"log"
	"net/http"
	"os"
)

var storageURL = envOrDefault("STORAGE_URL", "http://localhost:8081")

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func main() {
	server := &http.Server{
		Addr:    ":8082",
		Handler: newRouter(),
	}

	log.Println("Analyzer is starting on :8082")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
