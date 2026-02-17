package models

// AnalyzeRequest triggers log analysis for a specific pod
type AnalyzeRequest struct {
	PodName   string `json:"pod_name"`
	Namespace string `json:"namespace"`
	TimeRange string `json:"time_range"` // e.g. "5m", "1h"
}

// DevOpsQueryRequest is a natural language query about DevOps issues
type DevOpsQueryRequest struct {
	Query     string `json:"query"`
	Namespace string `json:"namespace,omitempty"`
	TimeRange string `json:"time_range,omitempty"`
	TopK      *int   `json:"top_k,omitempty"`
}

// IngestRequest triggers codebase ingestion
type IngestRequest struct {
	RepoPath string `json:"repo_path"`
	RepoName string `json:"repo_name"`
}

// CodeSearchRequest searches code chunks by query
type CodeSearchRequest struct {
	Query    string `json:"query"`
	RepoName string `json:"repo_name,omitempty"`
	Language string `json:"language,omitempty"`
	TopK     *int   `json:"top_k,omitempty"`
}
