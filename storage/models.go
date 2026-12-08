package main

type ArtifactMetadata struct {
	ArtifactID   string `json:"artifact_id"`
	Filename     string `json:"filename"`
	StudentID    string `json:"student_id"`
	AssignmentID string `json:"assignment_id"`
	Size         int64  `json:"size"`
}

type ArtifactUploadResponse struct {
	Status     string `json:"status"`
	ArtifactID string `json:"artifact_id"`
	Filename   string `json:"filename"`
}
