package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

const maxArtifactSize = 50 << 20

func analyzeArtifact(artifactID string) (AnalysisReport, error) {
	report := AnalysisReport{
		ReportID:   uuid.NewString(),
		ArtifactID: artifactID,
		Status:     "passed",
		FoundFiles: []string{},
		Errors:     []string{},
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	artifactURL := storageURL + "/artifacts/" + url.PathEscape(artifactID)

	req, err := http.NewRequest(http.MethodGet, artifactURL, nil)
	if err != nil {
		return report, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return report, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return report, fmt.Errorf("storage returned status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxArtifactSize+1))
	if err != nil {
		return report, err
	}

	if int64(len(data)) > maxArtifactSize {
		return report, fmt.Errorf("artifact is too large")
	}

	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return report, fmt.Errorf("invalid ZIP archive")
	}

	for _, file := range archive.File {
		if file.FileInfo().IsDir() {
			continue
		}

		report.TotalFiles++

		extension := strings.ToLower(filepath.Ext(file.Name))

		if isSourceFile(extension) {
			report.SourceFiles++
			report.FoundFiles = append(report.FoundFiles, file.Name)
		}
	}

	if report.TotalFiles == 0 {
		report.Errors = append(report.Errors, "Archive contains no files")
	}

	if report.SourceFiles == 0 {
		report.Errors = append(report.Errors, "No source code files found")
	}

	if len(report.Errors) > 0 {
		report.Status = "failed"
	}

	return report, nil
}

func isSourceFile(extension string) bool {
	extensions := map[string]bool{
		".go":    true,
		".py":    true,
		".c":     true,
		".h":     true,
		".cpp":   true,
		".hpp":   true,
		".java":  true,
		".js":    true,
		".ts":    true,
		".jsx":   true,
		".tsx":   true,
		".rs":    true,
		".php":   true,
		".rb":    true,
		".cs":    true,
		".kt":    true,
		".swift": true,
		".sh":    true,
		".sql":   true,
	}

	return extensions[extension]
}
