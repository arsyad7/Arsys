package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/arsyakaukabi/ai-cad/internal/client/loki"
	"github.com/arsyakaukabi/ai-cad/internal/config"
	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/arsyakaukabi/ai-cad/internal/repository"
	"github.com/pgvector/pgvector-go"
)

type AnalyzerService struct {
	incidentRepo     repository.IncidentRepository
	codeChunkRepo    repository.CodeChunkRepository
	embeddingService *EmbeddingService
	llmService       *LLMService
	lokiClient       *loki.Client
	config           *config.Config
}

func NewAnalyzerService(
	incidentRepo repository.IncidentRepository,
	codeChunkRepo repository.CodeChunkRepository,
	embeddingService *EmbeddingService,
	llmService *LLMService,
	lokiClient *loki.Client,
	cfg *config.Config,
) *AnalyzerService {
	return &AnalyzerService{
		incidentRepo:     incidentRepo,
		codeChunkRepo:    codeChunkRepo,
		embeddingService: embeddingService,
		llmService:       llmService,
		lokiClient:       lokiClient,
		config:           cfg,
	}
}

// AnalyzePod performs complete log analysis for a specific pod
func (s *AnalyzerService) AnalyzePod(ctx context.Context, req *models.AnalyzeRequest) (*models.AnalysisResponse, error) {
	startTime := time.Now()

	// Step 1: Query Loki for logs
	logs, err := s.fetchLogs(ctx, req.PodName, req.Namespace, req.TimeRange)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch logs: %w", err)
	}

	if len(logs) == 0 {
		return nil, fmt.Errorf("no logs found for pod %s in namespace %s", req.PodName, req.Namespace)
	}

	// Step 2: Extract error context and generate embedding
	errorContext := extractErrorContext(logs)
	embedding, err := s.embeddingService.GenerateEmbedding(ctx, errorContext)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	// Step 3: Find similar past incidents
	similarIncidents, _ := s.incidentRepo.FindSimilar(
		ctx, embedding, s.config.RAGTopK, s.config.RAGSimilarityThreshold,
	)

	// Step 3b: Find relevant code chunks
	var relevantCode []models.SimilarCodeChunk
	if s.codeChunkRepo != nil {
		relevantCode, _ = s.codeChunkRepo.FindSimilar(
			ctx, embedding, s.config.RAGCodeTopK, s.config.RAGCodeSimilarityThreshold,
		)
	}

	// Step 4: Build LLM prompt and generate analysis
	prompt := buildEnhancedDevOpsPrompt(req.PodName, req.Namespace, logs, similarIncidents, relevantCode)
	analysis, err := s.llmService.Generate(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate analysis: %w", err)
	}

	// Step 5: Parse structured output
	result := parseAnalysis(analysis)
	result.RelatedIncidents = similarIncidents
	result.RelevantCode = relevantCode
	result.Logs = convertToLogEntries(logs)
	result.ProcessingTimeMs = time.Since(startTime).Milliseconds()

	// Step 6: Store incident in database
	incident := &models.Incident{
		PodName:      req.PodName,
		Namespace:    req.Namespace,
		ErrorType:    detectErrorType(result.Problem),
		Severity:     determineSeverity(result.Confidence, result.Impact),
		LogSnippet:   errorContext,
		Summary:      result.Problem,
		RootCause:    result.RootCause,
		Impact:       result.Impact,
		SuggestedFix: result.SuggestedFix,
		Confidence:   result.Confidence,
		Embedding:    pgvector.NewVector(toFloat32(embedding)),
		Source:       "manual",
		Metadata:     map[string]any{"time_range": req.TimeRange},
	}
	_ = s.incidentRepo.Create(ctx, incident)

	return result, nil
}

// Query handles DevOps questions with RAG
func (s *AnalyzerService) Query(ctx context.Context, req *models.DevOpsQueryRequest) (*models.AnalysisResponse, error) {
	startTime := time.Now()

	// Generate embedding for query
	queryEmbedding, err := s.embeddingService.GenerateEmbedding(ctx, req.Query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	topK := s.config.RAGTopK
	if req.TopK != nil && *req.TopK > 0 {
		topK = *req.TopK
	}

	// Find similar incidents
	similarIncidents, _ := s.incidentRepo.FindSimilar(
		ctx, queryEmbedding, topK, s.config.RAGSimilarityThreshold,
	)

	// Optionally fetch logs from Loki
	var logs []loki.ParsedLog
	if req.Namespace != "" && req.TimeRange != "" {
		duration, err := parseDuration(req.TimeRange)
		if err == nil {
			end := time.Now()
			start := end.Add(-duration)
			query := loki.QueryNamespaceErrors(req.Namespace)
			resp, err := s.lokiClient.QueryRange(ctx, query, start, end, s.config.LokiQueryLimit)
			if err == nil {
				logs = resp.ParseLogs()
			}
		}
	}

	// Find relevant code chunks
	var relevantCode []models.SimilarCodeChunk
	if s.codeChunkRepo != nil {
		relevantCode, _ = s.codeChunkRepo.FindSimilar(
			ctx, queryEmbedding, s.config.RAGCodeTopK, s.config.RAGCodeSimilarityThreshold,
		)
	}

	// Build prompt and generate
	prompt := buildEnhancedQueryPrompt(req.Query, logs, similarIncidents, relevantCode)
	answer, err := s.llmService.Generate(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate answer: %w", err)
	}

	result := parseAnalysis(answer)
	result.RelatedIncidents = similarIncidents
	result.RelevantCode = relevantCode
	result.Logs = convertToLogEntries(logs)
	result.ProcessingTimeMs = time.Since(startTime).Milliseconds()

	return result, nil
}

func (s *AnalyzerService) fetchLogs(ctx context.Context, podName, namespace, timeRange string) ([]loki.ParsedLog, error) {
	duration, err := parseDuration(timeRange)
	if err != nil {
		return nil, err
	}

	end := time.Now()
	start := end.Add(-duration)
	query := loki.QueryPodErrors(podName, namespace)

	resp, err := s.lokiClient.QueryRange(ctx, query, start, end, s.config.LokiQueryLimit)
	if err != nil {
		return nil, err
	}

	return resp.ParseLogs(), nil
}

func extractErrorContext(logs []loki.ParsedLog) string {
	var b strings.Builder
	limit := 20
	if len(logs) < limit {
		limit = len(logs)
	}
	for i := 0; i < limit; i++ {
		b.WriteString(fmt.Sprintf("[%s] %s\n", logs[i].Timestamp.Format("15:04:05"), logs[i].Message))
	}
	return b.String()
}

func buildEnhancedDevOpsPrompt(podName, namespace string, logs []loki.ParsedLog, similar []models.Incident, codeChunks []models.SimilarCodeChunk) string {
	logCtx := extractErrorContext(logs)
	simCtx := buildSimilarContext(similar)
	codeCtx := buildCodeContext(codeChunks)

	return fmt.Sprintf(`You are Arsys, an AI DevOps assistant specializing in Kubernetes troubleshooting.

Analyze the following pod logs and provide structured diagnostics.

**Pod Information:**
- Pod Name: %s
- Namespace: %s
- Log Count: %d

**Recent Error Logs:**
%s

**Similar Past Incidents:**
%s

**Relevant Source Code:**
%s

Provide your analysis in this EXACT format (use these exact headers):

Problem:
[Describe what is happening in 1-2 sentences]

Root Cause:
[Explain why this is happening - be specific about the technical cause. Reference specific code files/functions if relevant.]

Impact:
[What services/users are affected]

Suggested Fix:
[Step-by-step fix, be specific with kubectl commands if applicable. If a code change is needed, reference the specific file and function.]

Confidence:
[A number between 0.0 and 1.0]`, podName, namespace, len(logs), logCtx, simCtx, codeCtx)
}

func buildEnhancedQueryPrompt(query string, logs []loki.ParsedLog, similar []models.Incident, codeChunks []models.SimilarCodeChunk) string {
	var logCtx string
	if len(logs) > 0 {
		logCtx = fmt.Sprintf("\n**Recent Logs:**\n%s\n", extractErrorContext(logs))
	}
	simCtx := buildSimilarContext(similar)
	codeCtx := buildCodeContext(codeChunks)

	return fmt.Sprintf(`You are Arsys, an AI DevOps assistant.

**User Question:**
%s
%s
**Similar Past Incidents:**
%s

**Relevant Source Code:**
%s

Provide your answer in this EXACT format:

Problem:
[What is happening]

Root Cause:
[Why it's happening - reference specific code files/functions if relevant]

Impact:
[What's affected]

Suggested Fix:
[How to fix it - reference specific files if a code change is needed]

Confidence:
[0.0-1.0]`, query, logCtx, simCtx, codeCtx)
}

func buildCodeContext(chunks []models.SimilarCodeChunk) string {
	if len(chunks) == 0 {
		return "(No relevant source code found)"
	}
	var b strings.Builder
	for i, chunk := range chunks {
		b.WriteString(fmt.Sprintf("[Code %d] %s:%d-%d (%s %s)\n```%s\n%s\n```\n\n",
			i+1, chunk.FilePath, chunk.StartLine, chunk.EndLine,
			chunk.ChunkType, chunk.ChunkName,
			chunk.Language, truncateCode(chunk.ChunkText, 800),
		))
	}
	return b.String()
}

func truncateCode(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "\n... (truncated)"
}

func buildSimilarContext(incidents []models.Incident) string {
	if len(incidents) == 0 {
		return "(No similar past incidents found)"
	}
	var b strings.Builder
	for i, inc := range incidents {
		b.WriteString(fmt.Sprintf("[Incident %d] Pod: %s/%s | Problem: %s | Fix: %s\n",
			i+1, inc.Namespace, inc.PodName, inc.Summary, inc.SuggestedFix))
	}
	return b.String()
}

func parseAnalysis(text string) *models.AnalysisResponse {
	result := &models.AnalysisResponse{Confidence: 0.5}

	sections := map[string]*string{
		"Problem:":       &result.Problem,
		"Root Cause:":    &result.RootCause,
		"Impact:":        &result.Impact,
		"Suggested Fix:": &result.SuggestedFix,
	}

	lines := strings.Split(text, "\n")
	var current *string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Strip markdown bold markers (e.g. **Problem:** → Problem:)
		cleaned := strings.ReplaceAll(trimmed, "**", "")
		// Also strip leading markdown headers (e.g. ## Problem: → Problem:)
		cleaned = strings.TrimLeft(cleaned, "# ")

		// Check for section headers
		matched := false
		for header, section := range sections {
			if strings.HasPrefix(cleaned, header) {
				current = section
				content := strings.TrimSpace(strings.TrimPrefix(cleaned, header))
				if content != "" {
					*current = content
				}
				matched = true
				break
			}
		}

		if strings.HasPrefix(cleaned, "Confidence:") {
			confStr := strings.TrimSpace(strings.TrimPrefix(cleaned, "Confidence:"))
			var conf float64
			fmt.Sscanf(confStr, "%f", &conf)
			if conf > 0 && conf <= 1.0 {
				result.Confidence = conf
			}
			current = nil
			continue
		}

		if !matched && current != nil {
			if *current == "" {
				*current = trimmed
			} else {
				*current += "\n" + trimmed
			}
		}
	}

	return result
}

func detectErrorType(problem string) string {
	p := strings.ToLower(problem)
	switch {
	case strings.Contains(p, "crashloop") || strings.Contains(p, "crash loop"):
		return "CrashLoopBackOff"
	case strings.Contains(p, "oom") || strings.Contains(p, "out of memory"):
		return "OOMKilled"
	case strings.Contains(p, "image") && strings.Contains(p, "pull"):
		return "ImagePullBackOff"
	case strings.Contains(p, "pending"):
		return "PodPending"
	default:
		return "GeneralError"
	}
}

func determineSeverity(confidence float64, impact string) string {
	imp := strings.ToLower(impact)
	if strings.Contains(imp, "critical") || strings.Contains(imp, "down") || strings.Contains(imp, "unavailable") {
		return "critical"
	}
	if confidence > 0.8 {
		return "warning"
	}
	return "info"
}

func convertToLogEntries(logs []loki.ParsedLog) []models.LogEntry {
	entries := make([]models.LogEntry, len(logs))
	for i, l := range logs {
		entries[i] = models.LogEntry{
			Timestamp: l.Timestamp,
			Message:   l.Message,
			Labels:    l.Labels,
		}
	}
	return entries
}

func toFloat32(f64 []float64) []float32 {
	f32 := make([]float32, len(f64))
	for i, v := range f64 {
		f32[i] = float32(v)
	}
	return f32
}

func parseDuration(timeRange string) (time.Duration, error) {
	var value int
	var unit string
	_, err := fmt.Sscanf(timeRange, "%d%s", &value, &unit)
	if err != nil {
		return 0, fmt.Errorf("invalid time range: %s", timeRange)
	}
	switch unit {
	case "s":
		return time.Duration(value) * time.Second, nil
	case "m":
		return time.Duration(value) * time.Minute, nil
	case "h":
		return time.Duration(value) * time.Hour, nil
	default:
		return 0, fmt.Errorf("unknown time unit: %s", unit)
	}
}
