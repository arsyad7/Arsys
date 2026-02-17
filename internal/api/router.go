package api

import (
	"github.com/arsyakaukabi/ai-cad/internal/api/handlers"
	"github.com/arsyakaukabi/ai-cad/internal/client/loki"
	"github.com/arsyakaukabi/ai-cad/internal/config"
	"github.com/arsyakaukabi/ai-cad/internal/repository"
	"github.com/arsyakaukabi/ai-cad/internal/service"
	"github.com/arsyakaukabi/ai-cad/pkg/logger"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type RouterDeps struct {
	Analyzer         *service.AnalyzerService
	EmbeddingService *service.EmbeddingService
	IncidentRepo     repository.IncidentRepository
	CodeChunkRepo    repository.CodeChunkRepository
	IngestionService *service.IngestionService
	LokiClient       *loki.Client
	Log              logger.Logger
	Config           *config.Config
}

func NewRouter(deps RouterDeps) *echo.Echo {
	e := echo.New()
	e.HideBanner = true

	// Global middleware
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:     true,
		LogStatus:  true,
		LogMethod:  true,
		LogLatency: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			deps.Log.Info("request",
				"method", v.Method,
				"uri", v.URI,
				"status", v.Status,
				"latency", v.Latency.String(),
			)
			return nil
		},
	}))

	// API routes
	apiGroup := e.Group("/api")

	// Health
	healthHandler := handlers.NewHealthHandler(deps.IncidentRepo, deps.EmbeddingService, deps.LokiClient)
	apiGroup.GET("/health", healthHandler.Health)

	// Analyze
	analyzeHandler := handlers.NewAnalyzeHandler(deps.Analyzer, deps.Log)
	apiGroup.POST("/analyze", analyzeHandler.Analyze)

	// Query
	queryHandler := handlers.NewQueryHandler(deps.Analyzer, deps.Log)
	apiGroup.POST("/query", queryHandler.Query)

	// Incidents
	incidentHandler := handlers.NewIncidentHandler(deps.IncidentRepo, deps.Log)
	apiGroup.GET("/incidents", incidentHandler.List)
	apiGroup.GET("/incidents/:id", incidentHandler.GetByID)
	apiGroup.POST("/incidents/:id/resolve", incidentHandler.Resolve)

	// Knowledge (Phase 2)
	knowledgeHandler := handlers.NewKnowledgeHandler(
		deps.IngestionService, deps.CodeChunkRepo,
		deps.EmbeddingService, deps.Log, deps.Config,
	)
	knowledge := apiGroup.Group("/knowledge")
	knowledge.POST("/ingest", knowledgeHandler.Ingest)
	knowledge.GET("/ingest/status/:id", knowledgeHandler.IngestStatus)
	knowledge.GET("/ingest/jobs", knowledgeHandler.ListJobs)
	knowledge.GET("/search", knowledgeHandler.Search)
	knowledge.POST("/search", knowledgeHandler.Search)
	knowledge.GET("/repos", knowledgeHandler.ListRepos)
	knowledge.DELETE("/repo/:name", knowledgeHandler.DeleteRepo)

	return e
}
