package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/arsyakaukabi/ai-cad/internal/api"
	"github.com/arsyakaukabi/ai-cad/internal/client/loki"
	"github.com/arsyakaukabi/ai-cad/internal/client/ollama"
	"github.com/arsyakaukabi/ai-cad/internal/config"
	"github.com/arsyakaukabi/ai-cad/internal/repository/postgres"
	"github.com/arsyakaukabi/ai-cad/internal/service"
	"github.com/arsyakaukabi/ai-cad/internal/service/notification"
	"github.com/arsyakaukabi/ai-cad/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}

	log := logger.New(cfg.LogLevel, cfg.LogFormat)
	log.Info("starting Arsys AI-Cad service")

	// Database
	dbPool, err := initDatabase(cfg, log)
	if err != nil {
		log.Fatal("failed to initialize database", "error", err)
	}
	defer dbPool.Close()
	log.Info("database connection established")

	// Ollama client
	ollamaClient := ollama.NewClient(cfg.OllamaBaseURL, cfg.OllamaTimeout)
	log.Info("ollama client initialized", "base_url", cfg.OllamaBaseURL)

	// Loki client
	lokiClient := loki.NewClient(cfg.LokiBaseURL, cfg.LokiTimeout)
	log.Info("loki client initialized", "base_url", cfg.LokiBaseURL)

	// Repositories
	incidentRepo := postgres.NewIncidentRepository(dbPool)
	codeChunkRepo := postgres.NewCodeChunkRepository(dbPool)

	// Core services
	embeddingService := service.NewEmbeddingService(ollamaClient, cfg.EmbeddingModel)
	llmService := service.NewLLMService(ollamaClient, cfg.LLMModel)
	ingestionService := service.NewIngestionService(codeChunkRepo, embeddingService, log, cfg)
	analyzerService := service.NewAnalyzerService(incidentRepo, codeChunkRepo, embeddingService, llmService, lokiClient, cfg)
	log.Info("services initialized",
		"embedding_model", cfg.EmbeddingModel,
		"llm_model", cfg.LLMModel,
	)

	// Notification service
	var notifiers []notification.Notifier
	if cfg.TelegramBotToken != "" && cfg.TelegramChatID != "" {
		notifiers = append(notifiers, notification.NewTelegramNotifier(cfg.TelegramBotToken, cfg.TelegramChatID))
		log.Info("telegram notification enabled")
	}
	if cfg.SlackWebhookURL != "" {
		notifiers = append(notifiers, notification.NewSlackNotifier(cfg.SlackWebhookURL))
		log.Info("slack notification enabled")
	}
	notificationService := notification.NewService(notifiers...)

	// Watcher service
	var watcherService *service.WatcherService
	if cfg.WatcherEnabled {
		watcherService = service.NewWatcherService(analyzerService, lokiClient, notificationService, cfg, log)
		watcherService.Start()
	}

	// HTTP server (Echo)
	e := api.NewRouter(api.RouterDeps{
		Analyzer:         analyzerService,
		EmbeddingService: embeddingService,
		IncidentRepo:     incidentRepo,
		CodeChunkRepo:    codeChunkRepo,
		IngestionService: ingestionService,
		LokiClient:       lokiClient,
		Log:              log,
		Config:           cfg,
	})

	go func() {
		addr := fmt.Sprintf(":%d", cfg.ServerPort)
		log.Info("starting HTTP server", "port", cfg.ServerPort)
		if err := e.Start(addr); err != nil {
			log.Info("server shutting down", "reason", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down...")

	// Stop watcher first
	if watcherService != nil {
		watcherService.Stop()
	}

	// Shutdown Echo
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", "error", err)
	}

	log.Info("Arsys exited gracefully")
}

func initDatabase(cfg *config.Config, log logger.Logger) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s pool_max_conns=%d",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
		cfg.DBSSLMode, cfg.DBMaxConnections,
	)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database config: %w", err)
	}

	poolConfig.MaxConnLifetime = time.Duration(cfg.DBMaxLifetimeMinutes) * time.Minute
	poolConfig.MaxConnIdleTime = 5 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	log.Debug("database connection pool created",
		"max_connections", cfg.DBMaxConnections,
		"max_lifetime_minutes", cfg.DBMaxLifetimeMinutes,
	)

	return pool, nil
}
