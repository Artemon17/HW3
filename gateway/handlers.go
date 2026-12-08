package main

import "net/http"

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Status:  "ok",
		Message: "Gateway is running",
	})
}
