package main

type StorageUploadResponse struct {
	Status     string `json:"status"`
	ArtifactID string `json:"artifact_id"`
	Filename   string `json:"filename"`
}

type AnalysisRequest struct {
	ArtifactID string `json:"artifact_id"`
}

type AnalysisReport struct {
	ReportID    string   `json:"report_id"`
	ArtifactID  string   `json:"artifact_id"`
	Status      string   `json:"status"`
	TotalFiles  int      `json:"total_files"`
	SourceFiles int      `json:"source_files"`
	FoundFiles  []string `json:"found_files"`
	Errors      []string `json:"errors"`
}

type Submission struct {
	SubmissionID string          `json:"submission_id"`
	StudentID    string          `json:"student_id"`
	AssignmentID string          `json:"assignment_id"`
	ArtifactID   string          `json:"artifact_id"`
	ReportID     string          `json:"report_id,omitempty"`
	Filename     string          `json:"filename"`
	Status       string          `json:"status"`
	Report       *AnalysisReport `json:"report,omitempty"`
}
