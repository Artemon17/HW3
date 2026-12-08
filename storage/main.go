package main

import (
	"log"
	"net/http"
)

func main() {
	server := &http.Server{
		Addr:    ":8081",
		Handler: newRouter(),
	}

	log.Println("Storage is starting on :8081")

	err := server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
