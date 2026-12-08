package main

import "net/http"

func newRouter() http.Handler {
	mux := http.NewServeMux() //эт маршрутизатор

	mux.HandleFunc("/health", healthHandler)

	return mux
}
