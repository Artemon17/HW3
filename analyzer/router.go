package main

import "net/http"

func newRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/analyze", analyzeHandler)
	mux.HandleFunc("/reports/{id}/view", getReportViewHandler)
	mux.HandleFunc("/reports/", getReportHandler)

	return mux
}
