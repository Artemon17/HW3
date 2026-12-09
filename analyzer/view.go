package main

import (
	"html/template"
	"net/http"
	"os"

	"github.com/google/uuid"
)

var reportPage = template.Must(template.New("report").Parse(`
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Отчёт анализа — ВышBuild</title>
    <style>
        * { box-sizing: border-box; }
        body {
            margin: 0;
            padding: 40px 20px;
            background: #f1f5f9;
            color: #1e293b;
            font-family: Arial, sans-serif;
        }
        .container {
            max-width: 800px;
            margin: auto;
        }
        h1 { margin-bottom: 8px; }
        .subtitle { color: #64748b; margin-bottom: 28px; }
        .card {
            background: white;
            padding: 24px;
            border-radius: 12px;
            margin-bottom: 20px;
            box-shadow: 0 2px 8px rgba(0,0,0,.05);
        }
        .status {
            display: inline-block;
            padding: 8px 14px;
            border-radius: 20px;
            font-weight: bold;
        }
        .passed { background: #dcfce7; color: #166534; }
        .failed { background: #fee2e2; color: #991b1b; }
        .stats {
            display: grid;
            grid-template-columns: repeat(2, 1fr);
            gap: 16px;
        }
        .stat {
            background: #f8fafc;
            padding: 20px;
            border-radius: 8px;
        }
        .number { font-size: 28px; font-weight: bold; }
        .muted { color: #64748b; font-size: 14px; }
        li { margin: 10px 0; overflow-wrap: anywhere; }
        .empty { color: #64748b; }
        code { overflow-wrap: anywhere; }
        @media (max-width: 500px) {
            .stats { grid-template-columns: 1fr; }
        }
    </style>
</head>
<body>
<div class="container">
    <h1>Отчёт анализа</h1>
    <p class="subtitle">ВышBuild — система проверки студенческих работ</p>

    <div class="card">
        <h2>Результат проверки</h2>
        <span class="status {{if eq .Status "passed"}}passed{{else}}failed{{end}}">
            {{if eq .Status "passed"}}Проверка пройдена{{else}}Проверка не пройдена{{end}}
        </span>
        <p class="muted">Report ID: <code>{{.ReportID}}</code></p>
        <p class="muted">Artifact ID: <code>{{.ArtifactID}}</code></p>
    </div>

    <div class="card">
        <h2>Статистика</h2>
        <div class="stats">
            <div class="stat">
                <div class="number">{{.TotalFiles}}</div>
                <div class="muted">Всего файлов</div>
            </div>
            <div class="stat">
                <div class="number">{{.SourceFiles}}</div>
                <div class="muted">Исходных файлов</div>
            </div>
        </div>
    </div>

    <div class="card">
        <h2>Найденные исходные файлы</h2>
        {{if .FoundFiles}}
        <ul>
            {{range .FoundFiles}}
            <li><code>{{.}}</code></li>
            {{end}}
        </ul>
        {{else}}
        <p class="empty">Исходные файлы не найдены.</p>
        {{end}}
    </div>

    <div class="card">
        <h2>Ошибки</h2>
        {{if .Errors}}
        <ul>
            {{range .Errors}}
            <li>{{.}}</li>
            {{end}}
        </ul>
        {{else}}
        <p class="empty">Ошибок не обнаружено.</p>
        {{end}}
    </div>
</div>
</body>
</html>
`))

func getReportViewHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	reportID := r.PathValue("id")

	if _, err := uuid.Parse(reportID); err != nil {
		http.Error(w, "Invalid report ID", http.StatusBadRequest)
		return
	}

	report, err := getReport(reportID)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Report not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Could not read report", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := reportPage.Execute(w, report); err != nil {
		return
	}
}
