package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/arsyakaukabi/ai-cad/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

type documentRepository struct {
	db *pgxpool.Pool
}

func NewDocumentRepository(db *pgxpool.Pool) repository.DocumentRepository {
	return &documentRepository{db: db}
}

func (r *documentRepository) Create(ctx context.Context, doc *models.Document) error {
	query := `
		INSERT INTO documents (id, content, embedding, metadata, source, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	doc.ID = uuid.New()
	doc.CreatedAt = time.Now()
	doc.UpdatedAt = time.Now()

	metadataJSON, err := json.Marshal(doc.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	_, err = r.db.Exec(ctx, query,
		doc.ID,
		doc.Content,
		doc.Embedding,
		metadataJSON,
		doc.Source,
		doc.CreatedAt,
		doc.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to insert document: %w", err)
	}

	return nil
}

func (r *documentRepository) FindSimilar(ctx context.Context, embedding []float64, topK int, threshold float64) ([]models.SimilarDocument, error) {
	query := `
		SELECT
			id, content, embedding, metadata, source, created_at, updated_at,
			1 - (embedding <=> $1) AS similarity
		FROM documents
		WHERE 1 - (embedding <=> $1) > $2
		ORDER BY embedding <=> $1
		LIMIT $3
	`

	vec := pgvector.NewVector(toFloat32(embedding))

	rows, err := r.db.Query(ctx, query, vec, threshold, topK)
	if err != nil {
		return nil, fmt.Errorf("failed to query similar documents: %w", err)
	}
	defer rows.Close()

	var results []models.SimilarDocument
	for rows.Next() {
		var doc models.SimilarDocument
		var metadataJSON []byte

		err := rows.Scan(
			&doc.ID,
			&doc.Content,
			&doc.Embedding,
			&metadataJSON,
			&doc.Source,
			&doc.CreatedAt,
			&doc.UpdatedAt,
			&doc.Similarity,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if err := json.Unmarshal(metadataJSON, &doc.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}

		results = append(results, doc)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("error iterating rows: %w", rows.Err())
	}

	return results, nil
}

func (r *documentRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Document, error) {
	query := `
		SELECT id, content, embedding, metadata, source, created_at, updated_at
		FROM documents
		WHERE id = $1
	`

	var doc models.Document
	var metadataJSON []byte

	err := r.db.QueryRow(ctx, query, id).Scan(
		&doc.ID,
		&doc.Content,
		&doc.Embedding,
		&metadataJSON,
		&doc.Source,
		&doc.CreatedAt,
		&doc.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("document not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	if err := json.Unmarshal(metadataJSON, &doc.Metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	return &doc, nil
}

func (r *documentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM documents WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("document not found")
	}

	return nil
}

func (r *documentRepository) Health(ctx context.Context) error {
	return r.db.Ping(ctx)
}
