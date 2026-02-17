package repository

import (
	"context"

	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/google/uuid"
)

type CodeChunkRepository interface {
	Create(ctx context.Context, chunk *models.CodeChunk) error
	CreateBatch(ctx context.Context, chunks []*models.CodeChunk) error
	FindSimilar(ctx context.Context, embedding []float64, topK int, threshold float64) ([]models.SimilarCodeChunk, error)
	FindSimilarByRepo(ctx context.Context, embedding []float64, repoName string, topK int, threshold float64) ([]models.SimilarCodeChunk, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.CodeChunk, error)
	DeleteByRepo(ctx context.Context, repoName string) (int64, error)
	DeleteByFile(ctx context.Context, repoName, filePath string) (int64, error)
	CountByRepo(ctx context.Context, repoName string) (int, error)
	ListRepos(ctx context.Context) ([]string, error)
	Health(ctx context.Context) error
}
