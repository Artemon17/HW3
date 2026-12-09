package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"
)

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
		Message: "Analyzer is running",
	})
}

func analyzeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var request AnalysisRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid JSON request",
		})
		return
	}

	request.ArtifactID = strings.TrimSpace(request.ArtifactID)

	if request.ArtifactID == "" {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Artifact ID is required",
		})
		return
	}

	report, err := analyzeArtifact(request.ArtifactID)
	if err != nil {
		log.Printf("Could not analyze artifact %s: %v", request.ArtifactID, err)
		writeJSON(w, http.StatusBadGateway, APIResponse{
			Status:  "error",
			Message: "Could not analyze artifact",
		})
		return
	}

	if err := saveReport(report); err != nil {
		log.Printf("Could not save report: %v", err)
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not save analysis report",
		})
		return
	}

	writeJSON(w, http.StatusOK, report)
}

func getReportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	reportID := strings.TrimPrefix(r.URL.Path, "/reports/")

	if reportID == "" || strings.Contains(reportID, "/") {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid report ID",
		})
		return
	}

	if _, err := uuid.Parse(reportID); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid report ID",
		})
		return
	}

	report, err := getReport(reportID)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusNotFound, APIResponse{
				Status:  "error",
				Message: "Report not found",
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not read report",
		})
		return
	}

	writeJSON(w, http.StatusOK, report)
}
