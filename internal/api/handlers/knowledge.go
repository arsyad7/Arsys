package handlers

import (
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/arsyakaukabi/ai-cad/internal/config"
	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/arsyakaukabi/ai-cad/internal/repository"
	"github.com/arsyakaukabi/ai-cad/internal/service"
	"github.com/arsyakaukabi/ai-cad/pkg/logger"
	"github.com/labstack/echo/v4"
)

type KnowledgeHandler struct {
	ingestionService *service.IngestionService
	codeChunkRepo    repository.CodeChunkRepository
	embeddingService *service.EmbeddingService
	log              logger.Logger
	config           *config.Config
}

func NewKnowledgeHandler(
	ingestionService *service.IngestionService,
	codeChunkRepo repository.CodeChunkRepository,
	embeddingService *service.EmbeddingService,
	log logger.Logger,
	cfg *config.Config,
) *KnowledgeHandler {
	return &KnowledgeHandler{
		ingestionService: ingestionService,
		codeChunkRepo:    codeChunkRepo,
		embeddingService: embeddingService,
		log:              log,
		config:           cfg,
	}
}

func (h *KnowledgeHandler) Ingest(c echo.Context) error {
	var req models.IngestRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid request body"})
	}

	if req.RepoPath == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "repo_path is required"})
	}

	if req.RepoName == "" {
		req.RepoName = filepath.Base(req.RepoPath)
	}

	// Async: return job immediately, process in background
	job, err := h.ingestionService.IngestAsync(&req)
	if err != nil {
		h.log.Error("failed to start ingestion", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to start ingestion",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusAccepted, job)
}

func (h *KnowledgeHandler) IngestStatus(c echo.Context) error {
	jobID := c.Param("id")
	if jobID == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "job id is required"})
	}

	job := h.ingestionService.GetJob(jobID)
	if job == nil {
		return c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "job not found"})
	}

	return c.JSON(http.StatusOK, job)
}

func (h *KnowledgeHandler) ListJobs(c echo.Context) error {
	jobs := h.ingestionService.ListJobs()
	return c.JSON(http.StatusOK, map[string]any{
		"jobs":  jobs,
		"total": len(jobs),
	})
}

func (h *KnowledgeHandler) Search(c echo.Context) error {
	startTime := time.Now()

	// Support both GET query params and POST body
	query := c.QueryParam("q")
	repoName := c.QueryParam("repo_name")
	topKStr := c.QueryParam("top_k")

	if query == "" {
		// Try POST body
		var req models.CodeSearchRequest
		if err := c.Bind(&req); err == nil && req.Query != "" {
			query = req.Query
			repoName = req.RepoName
			if req.TopK != nil {
				topKStr = strconv.Itoa(*req.TopK)
			}
		}
	}

	if query == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "query (q) is required"})
	}

	topK := h.config.RAGCodeTopK
	if topKStr != "" {
		if v, err := strconv.Atoi(topKStr); err == nil && v > 0 {
			topK = v
		}
	}

	// Generate embedding for search query
	embedding, err := h.embeddingService.GenerateEmbedding(c.Request().Context(), query)
	if err != nil {
		h.log.Error("failed to generate embedding for search", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to generate embedding"})
	}

	// Search code chunks
	var chunks []models.SimilarCodeChunk
	if repoName != "" {
		chunks, err = h.codeChunkRepo.FindSimilarByRepo(
			c.Request().Context(), embedding, repoName, topK, h.config.RAGCodeSimilarityThreshold,
		)
	} else {
		chunks, err = h.codeChunkRepo.FindSimilar(
			c.Request().Context(), embedding, topK, h.config.RAGCodeSimilarityThreshold,
		)
	}

	if err != nil {
		h.log.Error("failed to search code chunks", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to search code"})
	}

	return c.JSON(http.StatusOK, models.CodeSearchResponse{
		Chunks:       chunks,
		Total:        len(chunks),
		ProcessingMs: time.Since(startTime).Milliseconds(),
	})
}

func (h *KnowledgeHandler) DeleteRepo(c echo.Context) error {
	repoName := c.Param("name")
	if repoName == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "repo name is required"})
	}

	deleted, err := h.codeChunkRepo.DeleteByRepo(c.Request().Context(), repoName)
	if err != nil {
		h.log.Error("failed to delete repo", "repo", repoName, "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to delete repo"})
	}

	return c.JSON(http.StatusOK, map[string]any{
		"repo_name":      repoName,
		"chunks_deleted": deleted,
		"message":        "Repository deleted",
	})
}

func (h *KnowledgeHandler) ListRepos(c echo.Context) error {
	repos, err := h.codeChunkRepo.ListRepos(c.Request().Context())
	if err != nil {
		h.log.Error("failed to list repos", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to list repos"})
	}

	// Get chunk counts for each repo
	type repoInfo struct {
		Name       string `json:"name"`
		ChunkCount int    `json:"chunk_count"`
	}

	var result []repoInfo
	for _, name := range repos {
		count, _ := h.codeChunkRepo.CountByRepo(c.Request().Context(), name)
		result = append(result, repoInfo{Name: name, ChunkCount: count})
	}

	return c.JSON(http.StatusOK, map[string]any{
		"repos": result,
		"total": len(result),
	})
}
