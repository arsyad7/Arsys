package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
)

// Document is kept for Phase 2 knowledge base
type Document struct {
	ID        uuid.UUID       `json:"id"`
	Content   string          `json:"content"`
	Embedding pgvector.Vector `json:"-"`
	Metadata  map[string]any  `json:"metadata"`
	Source    string          `json:"source"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type SimilarDocument struct {
	Document
	Similarity float64 `json:"similarity"`
}

// Incident represents an analyzed log incident
type Incident struct {
	ID           uuid.UUID       `json:"id"`
	PodName      string          `json:"pod_name"`
	Namespace    string          `json:"namespace"`
	ErrorType    string          `json:"error_type"`
	Severity     string          `json:"severity"`
	LogSnippet   string          `json:"log_snippet,omitempty"`
	Summary      string          `json:"summary"`
	RootCause    string          `json:"root_cause"`
	Impact       string          `json:"impact"`
	SuggestedFix string          `json:"suggested_fix"`
	Confidence   float64         `json:"confidence"`
	Embedding    pgvector.Vector `json:"-"`
	Metadata     map[string]any  `json:"metadata,omitempty"`
	Source       string          `json:"source"` // "manual" or "auto"
	CreatedAt    time.Time       `json:"created_at"`
	ResolvedAt   *time.Time      `json:"resolved_at,omitempty"`
}

// LogEntry represents a single parsed log line
type LogEntry struct {
	Timestamp time.Time         `json:"timestamp"`
	Message   string            `json:"message"`
	Level     string            `json:"level,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
}
