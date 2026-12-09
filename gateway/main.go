package main

import (
	"log"
	"net/http"
)

const (
	storageURL  = "http://localhost:8081"
	analyzerURL = "http://localhost:8082"
)

func main() {
	server := &http.Server{
		Addr:    ":8080",
		Handler: newRouter(),
	}

	log.Println("Gateway is starting on :8080")

	err := server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
