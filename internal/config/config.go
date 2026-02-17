package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	// Database
	DBHost               string
	DBPort               int
	DBUser               string
	DBPassword           string
	DBName               string
	DBSSLMode            string
	DBMaxConnections     int
	DBMaxIdleConnections int
	DBMaxLifetimeMinutes int

	// Ollama
	OllamaBaseURL  string
	EmbeddingModel string
	LLMModel       string
	OllamaTimeout  time.Duration

	// Server
	ServerPort         int
	ServerReadTimeout  int
	ServerWriteTimeout int
	ServerIdleTimeout  int

	// RAG
	RAGTopK                    int
	RAGSimilarityThreshold     float64
	RAGMaxContextLength        int
	RAGCodeTopK                int
	RAGCodeSimilarityThreshold float64

	// Loki
	LokiBaseURL    string
	LokiTimeout    time.Duration
	LokiQueryLimit int

	// Watcher
	WatcherEnabled    bool
	WatcherInterval   time.Duration
	WatcherNamespaces []string

	// Ingestion
	IngestionMaxFileSize   int64
	IngestionBatchSize     int
	IngestionMaxChunkLines int
	IngestionWorkers       int

	// Notification
	TelegramBotToken string
	TelegramChatID   string
	SlackWebhookURL  string

	// Logging
	LogLevel  string
	LogFormat string

	// Application
	AppEnv string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		DBHost:               getEnv("DB_HOST", "localhost"),
		DBPort:               getEnvAsInt("DB_PORT", 55432),
		DBUser:               getEnv("DB_USER", "arsys"),
		DBPassword:           getEnv("DB_PASSWORD", "arsys123"),
		DBName:               getEnv("DB_NAME", "arsys"),
		DBSSLMode:            getEnv("DB_SSLMODE", "disable"),
		DBMaxConnections:     getEnvAsInt("DB_MAX_CONNECTIONS", 25),
		DBMaxIdleConnections: getEnvAsInt("DB_MAX_IDLE_CONNECTIONS", 5),
		DBMaxLifetimeMinutes: getEnvAsInt("DB_MAX_LIFETIME_MINUTES", 30),

		OllamaBaseURL:  getEnv("OLLAMA_BASE_URL", "http://localhost:11434"),
		EmbeddingModel: getEnv("EMBEDDING_MODEL", "nomic-embed-text"),
		LLMModel:       getEnv("LLM_MODEL", "llama3.2"),
		OllamaTimeout:  time.Duration(getEnvAsInt("OLLAMA_TIMEOUT_SECONDS", 120)) * time.Second,

		ServerPort:         getEnvAsInt("SERVER_PORT", 8080),
		ServerReadTimeout:  getEnvAsInt("SERVER_READ_TIMEOUT", 30),
		ServerWriteTimeout: getEnvAsInt("SERVER_WRITE_TIMEOUT", 30),
		ServerIdleTimeout:  getEnvAsInt("SERVER_IDLE_TIMEOUT", 60),

		RAGTopK:                    getEnvAsInt("RAG_TOP_K", 5),
		RAGSimilarityThreshold:     getEnvAsFloat("RAG_SIMILARITY_THRESHOLD", 0.7),
		RAGMaxContextLength:        getEnvAsInt("RAG_MAX_CONTEXT_LENGTH", 2000),
		RAGCodeTopK:                getEnvAsInt("RAG_CODE_TOP_K", 3),
		RAGCodeSimilarityThreshold: getEnvAsFloat("RAG_CODE_SIMILARITY_THRESHOLD", 0.6),

		LokiBaseURL:    getEnv("LOKI_BASE_URL", "http://localhost:3100"),
		LokiTimeout:    time.Duration(getEnvAsInt("LOKI_TIMEOUT_SECONDS", 30)) * time.Second,
		LokiQueryLimit: getEnvAsInt("LOKI_QUERY_LIMIT", 500),

		WatcherEnabled:    getEnvAsBool("WATCHER_ENABLED", true),
		WatcherInterval:   time.Duration(getEnvAsInt("WATCHER_INTERVAL_SECONDS", 60)) * time.Second,
		WatcherNamespaces: getEnvAsSlice("WATCHER_NAMESPACES", []string{"default"}),

		IngestionMaxFileSize:   int64(getEnvAsInt("INGESTION_MAX_FILE_SIZE", 1048576)),
		IngestionBatchSize:     getEnvAsInt("INGESTION_BATCH_SIZE", 50),
		IngestionMaxChunkLines: getEnvAsInt("INGESTION_MAX_CHUNK_LINES", 60),
		IngestionWorkers:       getEnvAsInt("INGESTION_WORKERS", 5),

		TelegramBotToken: getEnv("TELEGRAM_BOT_TOKEN", ""),
		TelegramChatID:   getEnv("TELEGRAM_CHAT_ID", ""),
		SlackWebhookURL:  getEnv("SLACK_WEBHOOK_URL", ""),

		LogLevel:  getEnv("LOG_LEVEL", "info"),
		LogFormat: getEnv("LOG_FORMAT", "json"),

		AppEnv: getEnv("APP_ENV", "development"),
	}

	if cfg.DBPassword == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			return floatVal
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

func getEnvAsSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, p := range parts {
			trimmed := strings.TrimSpace(p)
			if trimmed != "" {
				result = append(result, trimmed)
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return defaultValue
}
