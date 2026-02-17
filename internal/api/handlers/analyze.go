package handlers

import (
	"net/http"

	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/arsyakaukabi/ai-cad/internal/service"
	"github.com/arsyakaukabi/ai-cad/pkg/logger"
	"github.com/labstack/echo/v4"
)

type AnalyzeHandler struct {
	analyzer *service.AnalyzerService
	log      logger.Logger
}

func NewAnalyzeHandler(analyzer *service.AnalyzerService, log logger.Logger) *AnalyzeHandler {
	return &AnalyzeHandler{
		analyzer: analyzer,
		log:      log,
	}
}

// Analyze handles POST /api/analyze - triggers log analysis for a pod
func (h *AnalyzeHandler) Analyze(c echo.Context) error {
	var req models.AnalyzeRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid request body",
		})
	}

	if req.PodName == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "pod_name is required",
		})
	}
	if req.Namespace == "" {
		req.Namespace = "default"
	}
	if req.TimeRange == "" {
		req.TimeRange = "5m"
	}

	result, err := h.analyzer.AnalyzePod(c.Request().Context(), &req)
	if err != nil {
		h.log.Error("failed to analyze pod", "pod", req.PodName, "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Analysis failed",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, result)
}
