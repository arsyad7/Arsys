package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/arsyakaukabi/ai-cad/internal/client/loki"
	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/arsyakaukabi/ai-cad/internal/repository"
	"github.com/arsyakaukabi/ai-cad/internal/service"
	"github.com/labstack/echo/v4"
)

type HealthHandler struct {
	incidentRepo     repository.IncidentRepository
	embeddingService *service.EmbeddingService
	lokiClient       *loki.Client
}

func NewHealthHandler(
	incidentRepo repository.IncidentRepository,
	embeddingService *service.EmbeddingService,
	lokiClient *loki.Client,
) *HealthHandler {
	return &HealthHandler{
		incidentRepo:     incidentRepo,
		embeddingService: embeddingService,
		lokiClient:       lokiClient,
	}
}

// Health handles GET /api/health
func (h *HealthHandler) Health(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()

	services := make(map[string]string)

	// Check database
	if err := h.incidentRepo.Health(ctx); err != nil {
		services["database"] = "unhealthy: " + err.Error()
	} else {
		services["database"] = "healthy"
	}

	// Check Ollama
	if err := h.embeddingService.Health(ctx); err != nil {
		services["ollama"] = "unhealthy: " + err.Error()
	} else {
		services["ollama"] = "healthy"
	}

	// Check Loki
	if h.lokiClient != nil {
		if err := h.lokiClient.Health(ctx); err != nil {
			services["loki"] = "unhealthy: " + err.Error()
		} else {
			services["loki"] = "healthy"
		}
	}

	// Determine overall status
	status := "healthy"
	httpStatus := http.StatusOK
	for _, svcStatus := range services {
		if svcStatus != "healthy" {
			status = "degraded"
			httpStatus = http.StatusServiceUnavailable
			break
		}
	}

	return c.JSON(httpStatus, models.HealthResponse{
		Status:    status,
		Services:  services,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}
