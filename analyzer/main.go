package main

import (
	"log"
	"net/http"
)

const storageURL = "http://localhost:8081"

func main() {
	server := &http.Server{
		Addr:    ":8082",
		Handler: newRouter(),
	}

	log.Println("Analyzer is starting on :8082")

	err := server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
