package models

// AnalysisResponse is the structured output from log analysis
type AnalysisResponse struct {
	Problem          string             `json:"problem"`
	RootCause        string             `json:"root_cause"`
	Impact           string             `json:"impact"`
	SuggestedFix     string             `json:"suggested_fix"`
	Confidence       float64            `json:"confidence"`
	RelatedIncidents []Incident         `json:"related_incidents,omitempty"`
	RelevantCode     []SimilarCodeChunk `json:"relevant_code,omitempty"`
	Logs             []LogEntry         `json:"logs,omitempty"`
	ProcessingTimeMs int64              `json:"processing_time_ms"`
}

// IncidentListResponse is a paginated list of incidents
type IncidentListResponse struct {
	Incidents []Incident `json:"incidents"`
	Total     int        `json:"total"`
	Page      int        `json:"page"`
	PageSize  int        `json:"page_size"`
}

// HealthResponse reports service health status
type HealthResponse struct {
	Status    string            `json:"status"`
	Services  map[string]string `json:"services"`
	Timestamp string            `json:"timestamp"`
}

// ErrorResponse is a standard error payload
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// IngestResponse reports ingestion results
type IngestResponse struct {
	RepoName     string `json:"repo_name"`
	FilesScanned int    `json:"files_scanned"`
	ChunksStored int    `json:"chunks_stored"`
	ProcessingMs int64  `json:"processing_time_ms"`
	Errors       int    `json:"errors,omitempty"`
}

// CodeSearchResponse returns matching code chunks
type CodeSearchResponse struct {
	Chunks       []SimilarCodeChunk `json:"chunks"`
	Total        int                `json:"total"`
	ProcessingMs int64              `json:"processing_time_ms"`
}
