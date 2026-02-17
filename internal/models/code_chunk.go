package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
)

type ChunkType string

const (
	ChunkTypeFunction ChunkType = "function"
	ChunkTypeStruct   ChunkType = "struct"
	ChunkTypeFile     ChunkType = "file"
	ChunkTypeBlock    ChunkType = "block"
)

type CodeChunk struct {
	ID        uuid.UUID       `json:"id"`
	RepoName  string          `json:"repo_name"`
	FilePath  string          `json:"file_path"`
	Language  string          `json:"language"`
	ChunkType ChunkType       `json:"chunk_type"`
	ChunkName string          `json:"chunk_name,omitempty"`
	ChunkText string          `json:"chunk_text"`
	StartLine int             `json:"start_line"`
	EndLine   int             `json:"end_line"`
	Embedding pgvector.Vector `json:"-"`
	Metadata  map[string]any  `json:"metadata,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type SimilarCodeChunk struct {
	CodeChunk
	Similarity float64 `json:"similarity"`
}

// IngestionJob tracks async ingestion progress
type IngestionJob struct {
	ID           string    `json:"id"`
	RepoName     string    `json:"repo_name"`
	RepoPath     string    `json:"repo_path"`
	Status       string    `json:"status"` // pending, chunking, embedding, storing, completed, failed
	FilesScanned int       `json:"files_scanned"`
	TotalChunks  int       `json:"total_chunks"`
	ChunksStored int       `json:"chunks_stored"`
	Errors       int       `json:"errors,omitempty"`
	ErrorMessage string    `json:"error_message,omitempty"`
	ProcessingMs int64     `json:"processing_time_ms"`
	StartedAt    time.Time `json:"started_at"`
	CompletedAt  time.Time `json:"completed_at,omitempty"`
}
