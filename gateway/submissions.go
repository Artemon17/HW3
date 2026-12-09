package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

const maxUploadSize = 50 << 20

func createSubmissionHandler(w http.ResponseWriter, r *http.Request) {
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

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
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

	studentID := strings.TrimSpace(r.FormValue("student_id"))
	assignmentID := strings.TrimSpace(r.FormValue("assignment_id"))

	if studentID == "" || assignmentID == "" {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Student ID and assignment ID are required",
		})
		return
	}

	fileData, err := io.ReadAll(io.LimitReader(file, maxUploadSize+1))
	if err != nil || int64(len(fileData)) > maxUploadSize {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Could not read file or file is too large",
		})
		return
	}

	artifact, err := uploadToStorage(
		fileData,
		filepath.Base(header.Filename),
		studentID,
		assignmentID,
	)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, APIResponse{
			Status:  "error",
			Message: "Could not upload artifact to Storage",
		})
		return
	}

	submission := Submission{
		SubmissionID: uuid.NewString(),
		StudentID:    studentID,
		AssignmentID: assignmentID,
		ArtifactID:   artifact.ArtifactID,
		Filename:     artifact.Filename,
		Status:       "analysis_failed",
	}

	report, err := requestAnalysis(artifact.ArtifactID)
	if err != nil {
		if saveErr := saveSubmission(submission); saveErr != nil {
			writeJSON(w, http.StatusInternalServerError, APIResponse{
				Status:  "error",
				Message: "Analysis failed and submission could not be saved",
			})
			return
		}

		writeJSON(w, http.StatusBadGateway, submission)
		return
	}

	submission.ReportID = report.ReportID
	submission.Report = &report
	submission.Status = "completed"

	if err := saveSubmission(submission); err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not save submission",
		})
		return
	}

	writeJSON(w, http.StatusCreated, submission)
}

func uploadToStorage(
	fileData []byte,
	filename string,
	studentID string,
	assignmentID string,
) (StorageUploadResponse, error) {
	var result StorageUploadResponse

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return result, err
	}

	if _, err := part.Write(fileData); err != nil {
		return result, err
	}

	if err := writer.WriteField("student_id", studentID); err != nil {
		return result, err
	}

	if err := writer.WriteField("assignment_id", assignmentID); err != nil {
		return result, err
	}

	if err := writer.Close(); err != nil {
		return result, err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		storageURL+"/artifacts",
		&body,
	)
	if err != nil {
		return result, err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return result, fmt.Errorf("storage returned status %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return result, err
	}

	if result.ArtifactID == "" {
		return result, fmt.Errorf("storage returned empty artifact ID")
	}

	return result, nil
}

func requestAnalysis(artifactID string) (AnalysisReport, error) {
	var report AnalysisReport

	request := AnalysisRequest{
		ArtifactID: artifactID,
	}

	var body bytes.Buffer

	if err := json.NewEncoder(&body).Encode(request); err != nil {
		return report, err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		analyzerURL+"/analyze",
		&body,
	)
	if err != nil {
		return report, err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 35 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return report, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return report, fmt.Errorf("analyzer returned status %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		return report, err
	}

	return report, nil
}

func saveSubmission(submission Submission) error {
	if err := os.MkdirAll("data/submissions", 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(submission, "", "  ")
	if err != nil {
		return err
	}

	path := filepath.Join(
		"data/submissions",
		submission.SubmissionID+".json",
	)

	return os.WriteFile(path, data, 0644)
}

func getSubmissionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	submissionID := strings.TrimPrefix(r.URL.Path, "/submissions/")

	if submissionID == "" || strings.Contains(submissionID, "/") {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid submission ID",
		})
		return
	}

	if _, err := uuid.Parse(submissionID); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid submission ID",
		})
		return
	}

	path := filepath.Join("data/submissions", submissionID+".json")

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusNotFound, APIResponse{
				Status:  "error",
				Message: "Submission not found",
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not read submission",
		})
		return
	}

	var submission Submission

	if err := json.Unmarshal(data, &submission); err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not decode submission",
		})
		return
	}

	writeJSON(w, http.StatusOK, submission)
}

func listSubmissionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Status:  "error",
			Message: "Method not allowed",
		})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/assignments/")
	parts := strings.Split(path, "/")

	if len(parts) != 2 || parts[0] == "" || parts[1] != "submissions" {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid request path",
		})
		return
	}

	assignmentID := parts[0]

	entries, err := os.ReadDir("data/submissions")
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusOK, []Submission{})
			return
		}

		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not read submissions",
		})
		return
	}

	submissions := make([]Submission, 0)

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		data, err := os.ReadFile(
			filepath.Join("data/submissions", entry.Name()),
		)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, APIResponse{
				Status:  "error",
				Message: "Could not read submission",
			})
			return
		}

		var submission Submission

		if err := json.Unmarshal(data, &submission); err != nil {
			writeJSON(w, http.StatusInternalServerError, APIResponse{
				Status:  "error",
				Message: "Could not decode submission",
			})
			return
		}

		if submission.AssignmentID == assignmentID {
			submissions = append(submissions, submission)
		}
	}

	writeJSON(w, http.StatusOK, submissions)
}

func retryAnalysisHandler(w http.ResponseWriter, r *http.Request) {
	submissionID := r.PathValue("id")

	if _, err := uuid.Parse(submissionID); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			Status:  "error",
			Message: "Invalid submission ID",
		})
		return
	}

	path := filepath.Join("data/submissions", submissionID+".json")

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusNotFound, APIResponse{
				Status:  "error",
				Message: "Submission not found",
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not read submission",
		})
		return
	}

	var submission Submission

	if err := json.Unmarshal(data, &submission); err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not decode submission",
		})
		return
	}

	if submission.Status != "analysis_failed" {
		writeJSON(w, http.StatusConflict, APIResponse{
			Status:  "error",
			Message: "Submission does not require reanalysis",
		})
		return
	}

	report, err := requestAnalysis(submission.ArtifactID)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, APIResponse{
			Status:  "error",
			Message: "Analysis failed again",
		})
		return
	}

	submission.ReportID = report.ReportID
	submission.Report = &report
	submission.Status = "completed"

	if err := saveSubmission(submission); err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			Status:  "error",
			Message: "Could not update submission",
		})
		return
	}

	writeJSON(w, http.StatusOK, submission)
}
