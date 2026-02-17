package service

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/arsyakaukabi/ai-cad/internal/config"
	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/arsyakaukabi/ai-cad/internal/repository"
	"github.com/arsyakaukabi/ai-cad/pkg/logger"
	"github.com/google/uuid"
	"github.com/pgvector/pgvector-go"
)

type IngestionService struct {
	codeChunkRepo repository.CodeChunkRepository
	embedding     *EmbeddingService
	log           logger.Logger
	config        *config.Config

	// Job tracking
	mu   sync.RWMutex
	jobs map[string]*models.IngestionJob
}

func NewIngestionService(
	codeChunkRepo repository.CodeChunkRepository,
	embedding *EmbeddingService,
	log logger.Logger,
	cfg *config.Config,
) *IngestionService {
	return &IngestionService{
		codeChunkRepo: codeChunkRepo,
		embedding:     embedding,
		log:           log,
		config:        cfg,
		jobs:          make(map[string]*models.IngestionJob),
	}
}

// GetJob returns current job status
func (s *IngestionService) GetJob(jobID string) *models.IngestionJob {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if job, ok := s.jobs[jobID]; ok {
		cp := *job
		return &cp
	}
	return nil
}

// ListJobs returns all tracked jobs
func (s *IngestionService) ListJobs() []*models.IngestionJob {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*models.IngestionJob, 0, len(s.jobs))
	for _, job := range s.jobs {
		cp := *job
		result = append(result, &cp)
	}
	return result
}

func (s *IngestionService) updateJob(jobID string, fn func(*models.IngestionJob)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job, ok := s.jobs[jobID]; ok {
		fn(job)
	}
}

// IngestAsync validates the request and starts ingestion in background.
// Returns the job immediately so the caller can poll status.
func (s *IngestionService) IngestAsync(req *models.IngestRequest) (*models.IngestionJob, error) {
	// Validate repo path synchronously so caller gets immediate error
	info, err := os.Stat(req.RepoPath)
	if err != nil {
		return nil, fmt.Errorf("invalid repo path: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("repo path is not a directory: %s", req.RepoPath)
	}

	if req.RepoName == "" {
		req.RepoName = filepath.Base(req.RepoPath)
	}

	job := &models.IngestionJob{
		ID:        uuid.New().String(),
		RepoName:  req.RepoName,
		RepoPath:  req.RepoPath,
		Status:    "pending",
		StartedAt: time.Now(),
	}

	s.mu.Lock()
	s.jobs[job.ID] = job
	s.mu.Unlock()

	// Run ingestion in background
	go s.runIngestion(job.ID, req)

	return job, nil
}

// Ingest runs synchronous ingestion (kept for backward compatibility).
func (s *IngestionService) Ingest(ctx context.Context, req *models.IngestRequest) (*models.IngestResponse, error) {
	job, err := s.IngestAsync(req)
	if err != nil {
		return nil, err
	}

	// Wait for completion by polling
	for {
		time.Sleep(500 * time.Millisecond)
		current := s.GetJob(job.ID)
		if current == nil {
			return nil, fmt.Errorf("job disappeared")
		}
		if current.Status == "completed" || current.Status == "failed" {
			if current.Status == "failed" {
				return nil, fmt.Errorf("ingestion failed: %s", current.ErrorMessage)
			}
			return &models.IngestResponse{
				RepoName:     current.RepoName,
				FilesScanned: current.FilesScanned,
				ChunksStored: current.ChunksStored,
				ProcessingMs: current.ProcessingMs,
				Errors:       current.Errors,
			}, nil
		}
	}
}

func (s *IngestionService) runIngestion(jobID string, req *models.IngestRequest) {
	ctx := context.Background()
	startTime := time.Now()

	s.updateJob(jobID, func(j *models.IngestionJob) { j.Status = "chunking" })

	s.log.Info("starting codebase ingestion",
		"job_id", jobID,
		"repo_name", req.RepoName,
		"repo_path", req.RepoPath,
	)

	// Delete existing chunks for this repo (full re-ingestion)
	deleted, err := s.codeChunkRepo.DeleteByRepo(ctx, req.RepoName)
	if err != nil {
		s.failJob(jobID, startTime, fmt.Sprintf("failed to clear existing chunks: %v", err))
		return
	}
	if deleted > 0 {
		s.log.Info("cleared existing chunks", "repo_name", req.RepoName, "count", deleted)
	}

	// Walk and collect chunks
	allChunks, filesScanned, errCount := s.collectChunks(req)

	s.updateJob(jobID, func(j *models.IngestionJob) {
		j.FilesScanned = filesScanned
		j.TotalChunks = len(allChunks)
		j.Errors = errCount
		j.Status = "embedding"
	})

	s.log.Info("chunking complete",
		"job_id", jobID,
		"repo_name", req.RepoName,
		"files_scanned", filesScanned,
		"chunks_total", len(allChunks),
	)

	// Generate embeddings with worker pool
	embedded := s.generateEmbeddingsParallel(ctx, jobID, allChunks)

	s.updateJob(jobID, func(j *models.IngestionJob) { j.Status = "storing" })

	// Store in batches
	stored, storeErrs := s.storeBatches(ctx, embedded)

	elapsed := time.Since(startTime)

	s.updateJob(jobID, func(j *models.IngestionJob) {
		j.Status = "completed"
		j.ChunksStored = stored
		j.Errors += storeErrs
		j.ProcessingMs = elapsed.Milliseconds()
		j.CompletedAt = time.Now()
	})

	s.log.Info("ingestion complete",
		"job_id", jobID,
		"repo_name", req.RepoName,
		"files_scanned", filesScanned,
		"chunks_stored", stored,
		"errors", errCount+storeErrs,
		"duration", elapsed.String(),
	)
}

func (s *IngestionService) failJob(jobID string, startTime time.Time, msg string) {
	s.log.Error("ingestion failed", "job_id", jobID, "error", msg)
	s.updateJob(jobID, func(j *models.IngestionJob) {
		j.Status = "failed"
		j.ErrorMessage = msg
		j.ProcessingMs = time.Since(startTime).Milliseconds()
		j.CompletedAt = time.Now()
	})
}

func (s *IngestionService) collectChunks(req *models.IngestRequest) ([]*models.CodeChunk, int, int) {
	var allChunks []*models.CodeChunk
	filesScanned := 0
	errCount := 0

	_ = filepath.WalkDir(req.RepoPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}

		relPath, _ := filepath.Rel(req.RepoPath, path)
		relPath = filepath.ToSlash(relPath)

		if d.IsDir() {
			if shouldSkipPath(path) {
				return filepath.SkipDir
			}
			return nil
		}

		if shouldSkipPath(path) {
			return nil
		}

		language, supported := detectLanguage(path)
		if !supported {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}
		if info.Size() > s.config.IngestionMaxFileSize {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			errCount++
			return nil
		}

		if isBinaryFile(content) {
			return nil
		}

		filesScanned++

		var chunks []*models.CodeChunk
		if language == "go" {
			chunks = chunkGoFile(relPath, req.RepoName, content)
		} else {
			chunks = chunkByLines(relPath, req.RepoName, language, content, s.config.IngestionMaxChunkLines)
		}

		allChunks = append(allChunks, chunks...)
		return nil
	})

	return allChunks, filesScanned, errCount
}

// generateEmbeddingsParallel uses a worker pool to generate embeddings concurrently.
func (s *IngestionService) generateEmbeddingsParallel(ctx context.Context, jobID string, chunks []*models.CodeChunk) []*models.CodeChunk {
	workers := s.config.IngestionWorkers
	if workers < 1 {
		workers = 5
	}

	type indexedChunk struct {
		index int
		chunk *models.CodeChunk
	}

	input := make(chan indexedChunk, workers*2)
	output := make(chan indexedChunk, workers*2)

	var wg sync.WaitGroup
	var errCount int64
	var processed int64

	// Start workers
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ic := range input {
				emb, err := s.embedding.GenerateEmbedding(ctx, ic.chunk.ChunkText)
				if err != nil {
					s.log.Error("failed to generate embedding",
						"file", ic.chunk.FilePath,
						"chunk", ic.chunk.ChunkName,
						"error", err,
					)
					atomic.AddInt64(&errCount, 1)
					continue
				}
				ic.chunk.Embedding = pgvector.NewVector(toFloat32(emb))
				output <- ic

				done := atomic.AddInt64(&processed, 1)
				if done%20 == 0 {
					s.log.Info("embedding progress",
						"job_id", jobID,
						"done", done,
						"total", len(chunks),
						"progress", fmt.Sprintf("%.0f%%", float64(done)/float64(len(chunks))*100),
					)
					s.updateJob(jobID, func(j *models.IngestionJob) {
						j.ChunksStored = int(done)
					})
				}
			}
		}()
	}

	// Collector goroutine
	var result []*models.CodeChunk
	var resultMu sync.Mutex
	done := make(chan struct{})
	go func() {
		for ic := range output {
			resultMu.Lock()
			result = append(result, ic.chunk)
			resultMu.Unlock()
		}
		close(done)
	}()

	// Feed chunks to workers
	for i, chunk := range chunks {
		input <- indexedChunk{index: i, chunk: chunk}
	}
	close(input)

	// Wait for workers to finish, then close output
	wg.Wait()
	close(output)
	<-done

	s.updateJob(jobID, func(j *models.IngestionJob) {
		j.Errors += int(errCount)
	})

	return result
}

func (s *IngestionService) storeBatches(ctx context.Context, chunks []*models.CodeChunk) (int, int) {
	stored := 0
	errCount := 0
	batchSize := s.config.IngestionBatchSize

	for i := 0; i < len(chunks); i += batchSize {
		end := i + batchSize
		if end > len(chunks) {
			end = len(chunks)
		}
		batch := chunks[i:end]

		if err := s.codeChunkRepo.CreateBatch(ctx, batch); err != nil {
			s.log.Error("failed to store batch", "error", err)
			errCount += len(batch)
		} else {
			stored += len(batch)
		}
	}

	return stored, errCount
}
