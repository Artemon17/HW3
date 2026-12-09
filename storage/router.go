package main

import "net/http"

func newRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/artifacts", uploadArtifactHandler)
	mux.HandleFunc("/artifacts/", getArtifactHandler)

	return mux
}
