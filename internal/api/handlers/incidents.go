package handlers

import (
	"net/http"
	"strconv"

	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/arsyakaukabi/ai-cad/internal/repository"
	"github.com/arsyakaukabi/ai-cad/pkg/logger"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type IncidentHandler struct {
	incidentRepo repository.IncidentRepository
	log          logger.Logger
}

func NewIncidentHandler(incidentRepo repository.IncidentRepository, log logger.Logger) *IncidentHandler {
	return &IncidentHandler{
		incidentRepo: incidentRepo,
		log:          log,
	}
}

// List handles GET /api/incidents
func (h *IncidentHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	filters := repository.IncidentFilters{
		Namespace: c.QueryParam("namespace"),
		PodName:   c.QueryParam("pod_name"),
		ErrorType: c.QueryParam("error_type"),
		Severity:  c.QueryParam("severity"),
		Source:    c.QueryParam("source"),
		Page:      page,
		PageSize:  pageSize,
	}

	if resolved := c.QueryParam("resolved"); resolved != "" {
		val := resolved == "true"
		filters.Resolved = &val
	}

	incidents, total, err := h.incidentRepo.List(c.Request().Context(), filters)
	if err != nil {
		h.log.Error("failed to list incidents", "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to list incidents",
		})
	}

	return c.JSON(http.StatusOK, models.IncidentListResponse{
		Incidents: incidents,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	})
}

// GetByID handles GET /api/incidents/:id
func (h *IncidentHandler) GetByID(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid incident ID",
		})
	}

	incident, err := h.incidentRepo.GetByID(c.Request().Context(), id)
	if err != nil {
		h.log.Error("failed to get incident", "id", id, "error", err)
		return c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "Incident not found",
		})
	}

	return c.JSON(http.StatusOK, incident)
}

// Resolve handles POST /api/incidents/:id/resolve
func (h *IncidentHandler) Resolve(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid incident ID",
		})
	}

	if err := h.incidentRepo.MarkResolved(c.Request().Context(), id); err != nil {
		h.log.Error("failed to resolve incident", "id", id, "error", err)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "Failed to resolve incident",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Incident resolved",
		"id":      id.String(),
	})
}
