package repository

import (
	"context"

	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/google/uuid"
)

type DocumentRepository interface {
	// Create inserts a new document with embedding
	Create(ctx context.Context, doc *models.Document) error

	// FindSimilar returns documents similar to the given embedding
	FindSimilar(ctx context.Context, embedding []float64, topK int, threshold float64) ([]models.SimilarDocument, error)

	// GetByID retrieves a document by its ID
	GetByID(ctx context.Context, id uuid.UUID) (*models.Document, error)

	// Delete removes a document by ID
	Delete(ctx context.Context, id uuid.UUID) error

	// Health checks database connectivity
	Health(ctx context.Context) error
}
