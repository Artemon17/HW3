package main

import "net/http"

func newRouter() http.Handler {
	mux := http.NewServeMux() //эт маршрутизатор

	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/submissions", createSubmissionHandler)
	mux.HandleFunc("/submissions/", getSubmissionHandler)
	mux.HandleFunc("/assignments/", listSubmissionsHandler)
	mux.HandleFunc("POST /submissions/{id}/retry", retryAnalysisHandler)

	return mux
}
