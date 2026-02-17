package repository

import (
	"context"

	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/google/uuid"
)

type IncidentRepository interface {
	Create(ctx context.Context, incident *models.Incident) error
	FindSimilar(ctx context.Context, embedding []float64, topK int, threshold float64) ([]models.Incident, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Incident, error)
	List(ctx context.Context, filters IncidentFilters) ([]models.Incident, int, error)
	MarkResolved(ctx context.Context, id uuid.UUID) error
	Health(ctx context.Context) error
}

type IncidentFilters struct {
	Namespace string
	PodName   string
	ErrorType string
	Severity  string
	Source    string
	Resolved  *bool
	Page      int
	PageSize  int
}
