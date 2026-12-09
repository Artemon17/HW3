package main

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
