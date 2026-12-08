package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func saveReport(report AnalysisReport) error {
	if err := os.MkdirAll("data/reports", 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}

	reportPath := filepath.Join("data/reports", report.ReportID+".json")

	return os.WriteFile(reportPath, data, 0644)
}

func getReport(reportID string) (AnalysisReport, error) {
	var report AnalysisReport

	reportPath := filepath.Join("data/reports", reportID+".json")

	data, err := os.ReadFile(reportPath)
	if err != nil {
		return report, err
	}

	if err := json.Unmarshal(data, &report); err != nil {
		return report, err
	}

	return report, nil
}
