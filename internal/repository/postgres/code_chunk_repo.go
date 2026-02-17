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

type codeChunkRepository struct {
	db *pgxpool.Pool
}

func NewCodeChunkRepository(db *pgxpool.Pool) repository.CodeChunkRepository {
	return &codeChunkRepository{db: db}
}

func (r *codeChunkRepository) Create(ctx context.Context, chunk *models.CodeChunk) error {
	query := `
		INSERT INTO code_chunks (
			id, repo_name, file_path, language, chunk_type, chunk_name,
			chunk_text, start_line, end_line, embedding, metadata, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	chunk.ID = uuid.New()
	now := time.Now()
	chunk.CreatedAt = now
	chunk.UpdatedAt = now

	metadataJSON, err := json.Marshal(chunk.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	_, err = r.db.Exec(ctx, query,
		chunk.ID, chunk.RepoName, chunk.FilePath, chunk.Language,
		string(chunk.ChunkType), chunk.ChunkName, chunk.ChunkText,
		chunk.StartLine, chunk.EndLine, chunk.Embedding,
		metadataJSON, chunk.CreatedAt, chunk.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert code chunk: %w", err)
	}

	return nil
}

func (r *codeChunkRepository) CreateBatch(ctx context.Context, chunks []*models.CodeChunk) error {
	if len(chunks) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	query := `
		INSERT INTO code_chunks (
			id, repo_name, file_path, language, chunk_type, chunk_name,
			chunk_text, start_line, end_line, embedding, metadata, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	now := time.Now()
	for _, chunk := range chunks {
		chunk.ID = uuid.New()
		chunk.CreatedAt = now
		chunk.UpdatedAt = now

		metadataJSON, err := json.Marshal(chunk.Metadata)
		if err != nil {
			metadataJSON = []byte("{}")
		}

		batch.Queue(query,
			chunk.ID, chunk.RepoName, chunk.FilePath, chunk.Language,
			string(chunk.ChunkType), chunk.ChunkName, chunk.ChunkText,
			chunk.StartLine, chunk.EndLine, chunk.Embedding,
			metadataJSON, chunk.CreatedAt, chunk.UpdatedAt,
		)
	}

	results := r.db.SendBatch(ctx, batch)
	defer results.Close()

	for range chunks {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("failed to insert code chunk in batch: %w", err)
		}
	}

	return nil
}

func (r *codeChunkRepository) FindSimilar(ctx context.Context, embedding []float64, topK int, threshold float64) ([]models.SimilarCodeChunk, error) {
	query := `
		SELECT
			id, repo_name, file_path, language, chunk_type, chunk_name,
			chunk_text, start_line, end_line, metadata, created_at, updated_at,
			1 - (embedding <=> $1) AS similarity
		FROM code_chunks
		WHERE embedding IS NOT NULL AND 1 - (embedding <=> $1) > $2
		ORDER BY embedding <=> $1
		LIMIT $3
	`

	vec := pgvector.NewVector(toFloat32(embedding))
	return r.scanSimilarChunks(ctx, query, vec, threshold, topK)
}

func (r *codeChunkRepository) FindSimilarByRepo(ctx context.Context, embedding []float64, repoName string, topK int, threshold float64) ([]models.SimilarCodeChunk, error) {
	query := `
		SELECT
			id, repo_name, file_path, language, chunk_type, chunk_name,
			chunk_text, start_line, end_line, metadata, created_at, updated_at,
			1 - (embedding <=> $1) AS similarity
		FROM code_chunks
		WHERE embedding IS NOT NULL AND repo_name = $4 AND 1 - (embedding <=> $1) > $2
		ORDER BY embedding <=> $1
		LIMIT $3
	`

	vec := pgvector.NewVector(toFloat32(embedding))

	rows, err := r.db.Query(ctx, query, vec, threshold, topK, repoName)
	if err != nil {
		return nil, fmt.Errorf("failed to query similar code chunks: %w", err)
	}
	defer rows.Close()

	return r.collectSimilarChunks(rows)
}

func (r *codeChunkRepository) scanSimilarChunks(ctx context.Context, query string, vec pgvector.Vector, threshold float64, topK int) ([]models.SimilarCodeChunk, error) {
	rows, err := r.db.Query(ctx, query, vec, threshold, topK)
	if err != nil {
		return nil, fmt.Errorf("failed to query similar code chunks: %w", err)
	}
	defer rows.Close()

	return r.collectSimilarChunks(rows)
}

func (r *codeChunkRepository) collectSimilarChunks(rows pgx.Rows) ([]models.SimilarCodeChunk, error) {
	var results []models.SimilarCodeChunk
	for rows.Next() {
		var chunk models.SimilarCodeChunk
		var metadataJSON []byte
		var chunkType string

		err := rows.Scan(
			&chunk.ID, &chunk.RepoName, &chunk.FilePath, &chunk.Language,
			&chunkType, &chunk.ChunkName, &chunk.ChunkText,
			&chunk.StartLine, &chunk.EndLine, &metadataJSON,
			&chunk.CreatedAt, &chunk.UpdatedAt, &chunk.Similarity,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		chunk.ChunkType = models.ChunkType(chunkType)
		_ = json.Unmarshal(metadataJSON, &chunk.Metadata)
		results = append(results, chunk)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("error iterating rows: %w", rows.Err())
	}

	return results, nil
}

func (r *codeChunkRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.CodeChunk, error) {
	query := `
		SELECT
			id, repo_name, file_path, language, chunk_type, chunk_name,
			chunk_text, start_line, end_line, metadata, created_at, updated_at
		FROM code_chunks
		WHERE id = $1
	`

	var chunk models.CodeChunk
	var metadataJSON []byte
	var chunkType string

	err := r.db.QueryRow(ctx, query, id).Scan(
		&chunk.ID, &chunk.RepoName, &chunk.FilePath, &chunk.Language,
		&chunkType, &chunk.ChunkName, &chunk.ChunkText,
		&chunk.StartLine, &chunk.EndLine, &metadataJSON,
		&chunk.CreatedAt, &chunk.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("code chunk not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get code chunk: %w", err)
	}

	chunk.ChunkType = models.ChunkType(chunkType)
	_ = json.Unmarshal(metadataJSON, &chunk.Metadata)
	return &chunk, nil
}

func (r *codeChunkRepository) DeleteByRepo(ctx context.Context, repoName string) (int64, error) {
	result, err := r.db.Exec(ctx, "DELETE FROM code_chunks WHERE repo_name = $1", repoName)
	if err != nil {
		return 0, fmt.Errorf("failed to delete chunks for repo: %w", err)
	}
	return result.RowsAffected(), nil
}

func (r *codeChunkRepository) DeleteByFile(ctx context.Context, repoName, filePath string) (int64, error) {
	result, err := r.db.Exec(ctx, "DELETE FROM code_chunks WHERE repo_name = $1 AND file_path = $2", repoName, filePath)
	if err != nil {
		return 0, fmt.Errorf("failed to delete chunks for file: %w", err)
	}
	return result.RowsAffected(), nil
}

func (r *codeChunkRepository) CountByRepo(ctx context.Context, repoName string) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM code_chunks WHERE repo_name = $1", repoName).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count chunks: %w", err)
	}
	return count, nil
}

func (r *codeChunkRepository) ListRepos(ctx context.Context) ([]string, error) {
	rows, err := r.db.Query(ctx, "SELECT DISTINCT repo_name FROM code_chunks ORDER BY repo_name")
	if err != nil {
		return nil, fmt.Errorf("failed to list repos: %w", err)
	}
	defer rows.Close()

	var repos []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("failed to scan repo name: %w", err)
		}
		repos = append(repos, name)
	}
	return repos, rows.Err()
}

func (r *codeChunkRepository) Health(ctx context.Context) error {
	return r.db.Ping(ctx)
}
