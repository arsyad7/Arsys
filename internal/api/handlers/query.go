package handlers

import (
	"net/http"

	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/arsyakaukabi/ai-cad/internal/service"
	"github.com/arsyakaukabi/ai-cad/pkg/logger"
	"github.com/labstack/echo/v4"
)

type QueryHandler struct {
	analyzer *service.AnalyzerService
	log      logger.Logger
}

func NewQueryHandler(analyzer *service.AnalyzerService, log logger.Logger) *QueryHandler {
	return &QueryHandler{
		analyzer: analyzer,
		log:      log,
	}
}

// Query handles POST /api/query - DevOps question with RAG
func (h *QueryHandler) Query(c echo.Context) error {
	var req models.DevOpsQueryRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid request body",
		})
	}

	if req.Query == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "query is required",
		})
	}

	result, err := h.analyzer.Query(c.Request().Context(), &req)
	if err != nil {
		h.log.Error("failed to process query", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "Failed to process query",
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, result)
}
