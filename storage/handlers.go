package main

import (
	"archive/zip"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

const maxUploadSize = 50 << 20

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
		Message: "Storage is running",
	})
}

func uploadArtifactHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid multipart request or file too large",
		})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "File is required",
		})
		return
	}
	defer file.Close()

	studentID := r.FormValue("student_id")
	assignmentID := r.FormValue("assignment_id")

	if studentID == "" || assignmentID == "" {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Student ID and assignment ID are required",
		})
		return
	}

	if strings.ToLower(filepath.Ext(header.Filename)) != ".zip" {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Only ZIP files are allowed",
		})
		return
	}

	artifactID := uuid.New().String()

	tempFile, err := os.CreateTemp("data/artifacts", "*.tmp")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not create temporary file",
		})
		return
	}

	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	size, err := io.Copy(tempFile, file)
	if err != nil {
		tempFile.Close()
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not save uploaded file",
		})
		return
	}

	if err := tempFile.Close(); err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not close uploaded file",
		})
		return
	}

	archive, err := zip.OpenReader(tempPath)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid ZIP archive",
		})
		return
	}
	archive.Close()

	artifactPath := filepath.Join("data/artifacts", artifactID+".zip")

	if err := os.Rename(tempPath, artifactPath); err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not store archive",
		})
		return
	}

	metadata := ArtifactMetadata{
		ArtifactID:   artifactID,
		Filename:     filepath.Base(header.Filename),
		StudentID:    studentID,
		AssignmentID: assignmentID,
		Size:         size,
	}

	metadataJSON, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		os.Remove(artifactPath)
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not create metadata",
		})
		return
	}

	metadataPath := filepath.Join("data/metadata", artifactID+".json")

	if err := os.WriteFile(metadataPath, metadataJSON, 0644); err != nil {
		os.Remove(artifactPath)
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not save metadata",
		})
		return
	}

	writeJSON(w, http.StatusCreated, ArtifactUploadResponse{
		Status:     "ok",
		ArtifactID: artifactID,
		Filename:   metadata.Filename,
	})
}

func getArtifactHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	artifactID := strings.TrimPrefix(r.URL.Path, "/artifacts/")

	if artifactID == "" || strings.Contains(artifactID, "/") {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid artifact ID",
		})
		return
	}

	if _, err := uuid.Parse(artifactID); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid artifact ID",
		})
		return
	}

	artifactPath := filepath.Join("data/artifacts", artifactID+".zip")

	file, err := os.Open(artifactPath)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusNotFound, APIResponse{
				Status:  "error",
				Message: "Artifact not found",
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not open artifact",
		})
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+artifactID+".zip\"")

	http.ServeContent(w, r, artifactID+".zip", time.Time{}, file)
}
