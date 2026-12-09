package main

import (
	"log"
	"net/http"
	"os"
)

var storageURL = envOrDefault("STORAGE_URL", "http://localhost:8081")
var analyzerURL = envOrDefault("ANALYZER_URL", "http://localhost:8082")

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func main() {
	server := &http.Server{
		Addr:    ":8080",
		Handler: newRouter(),
	}

	log.Println("Gateway is starting on :8080")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
