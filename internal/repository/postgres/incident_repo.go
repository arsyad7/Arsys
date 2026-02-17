package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/arsyakaukabi/ai-cad/internal/models"
	"github.com/arsyakaukabi/ai-cad/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

type incidentRepository struct {
	db *pgxpool.Pool
}

func NewIncidentRepository(db *pgxpool.Pool) repository.IncidentRepository {
	return &incidentRepository{db: db}
}

func (r *incidentRepository) Create(ctx context.Context, incident *models.Incident) error {
	query := `
		INSERT INTO incidents (
			id, pod_name, namespace, error_type, severity, log_snippet,
			summary, root_cause, impact, suggested_fix, confidence,
			embedding, metadata, source, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`

	incident.ID = uuid.New()
	incident.CreatedAt = time.Now()

	metadataJSON, err := json.Marshal(incident.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	_, err = r.db.Exec(ctx, query,
		incident.ID,
		incident.PodName,
		incident.Namespace,
		incident.ErrorType,
		incident.Severity,
		incident.LogSnippet,
		incident.Summary,
		incident.RootCause,
		incident.Impact,
		incident.SuggestedFix,
		incident.Confidence,
		incident.Embedding,
		metadataJSON,
		incident.Source,
		incident.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to insert incident: %w", err)
	}

	return nil
}

func (r *incidentRepository) FindSimilar(ctx context.Context, embedding []float64, topK int, threshold float64) ([]models.Incident, error) {
	query := `
		SELECT
			id, pod_name, namespace, error_type, severity, log_snippet,
			summary, root_cause, impact, suggested_fix, confidence,
			metadata, source, created_at, resolved_at,
			1 - (embedding <=> $1) AS similarity
		FROM incidents
		WHERE embedding IS NOT NULL AND 1 - (embedding <=> $1) > $2
		ORDER BY embedding <=> $1
		LIMIT $3
	`

	vec := pgvector.NewVector(toFloat32(embedding))

	rows, err := r.db.Query(ctx, query, vec, threshold, topK)
	if err != nil {
		return nil, fmt.Errorf("failed to query similar incidents: %w", err)
	}
	defer rows.Close()

	var results []models.Incident
	for rows.Next() {
		var incident models.Incident
		var metadataJSON []byte
		var similarity float64

		err := rows.Scan(
			&incident.ID,
			&incident.PodName,
			&incident.Namespace,
			&incident.ErrorType,
			&incident.Severity,
			&incident.LogSnippet,
			&incident.Summary,
			&incident.RootCause,
			&incident.Impact,
			&incident.SuggestedFix,
			&incident.Confidence,
			&metadataJSON,
			&incident.Source,
			&incident.CreatedAt,
			&incident.ResolvedAt,
			&similarity,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		_ = json.Unmarshal(metadataJSON, &incident.Metadata)
		incident.Confidence = similarity
		results = append(results, incident)
	}

	return results, rows.Err()
}

func (r *incidentRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Incident, error) {
	query := `
		SELECT
			id, pod_name, namespace, error_type, severity, log_snippet,
			summary, root_cause, impact, suggested_fix, confidence,
			metadata, source, created_at, resolved_at
		FROM incidents
		WHERE id = $1
	`

	var incident models.Incident
	var metadataJSON []byte

	err := r.db.QueryRow(ctx, query, id).Scan(
		&incident.ID,
		&incident.PodName,
		&incident.Namespace,
		&incident.ErrorType,
		&incident.Severity,
		&incident.LogSnippet,
		&incident.Summary,
		&incident.RootCause,
		&incident.Impact,
		&incident.SuggestedFix,
		&incident.Confidence,
		&metadataJSON,
		&incident.Source,
		&incident.CreatedAt,
		&incident.ResolvedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("incident not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get incident: %w", err)
	}

	_ = json.Unmarshal(metadataJSON, &incident.Metadata)
	return &incident, nil
}

func (r *incidentRepository) List(ctx context.Context, filters repository.IncidentFilters) ([]models.Incident, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	argPos := 1

	if filters.Namespace != "" {
		where = append(where, fmt.Sprintf("namespace = $%d", argPos))
		args = append(args, filters.Namespace)
		argPos++
	}
	if filters.PodName != "" {
		where = append(where, fmt.Sprintf("pod_name = $%d", argPos))
		args = append(args, filters.PodName)
		argPos++
	}
	if filters.ErrorType != "" {
		where = append(where, fmt.Sprintf("error_type = $%d", argPos))
		args = append(args, filters.ErrorType)
		argPos++
	}
	if filters.Severity != "" {
		where = append(where, fmt.Sprintf("severity = $%d", argPos))
		args = append(args, filters.Severity)
		argPos++
	}
	if filters.Source != "" {
		where = append(where, fmt.Sprintf("source = $%d", argPos))
		args = append(args, filters.Source)
		argPos++
	}
	if filters.Resolved != nil {
		if *filters.Resolved {
			where = append(where, "resolved_at IS NOT NULL")
		} else {
			where = append(where, "resolved_at IS NULL")
		}
	}

	whereClause := strings.Join(where, " AND ")

	// Count
	var total int
	countQ := fmt.Sprintf("SELECT COUNT(*) FROM incidents WHERE %s", whereClause)
	if err := r.db.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count incidents: %w", err)
	}

	// Paginate
	page := filters.Page
	if page < 1 {
		page = 1
	}
	pageSize := filters.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	listQ := fmt.Sprintf(`
		SELECT
			id, pod_name, namespace, error_type, severity, log_snippet,
			summary, root_cause, impact, suggested_fix, confidence,
			metadata, source, created_at, resolved_at
		FROM incidents
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argPos, argPos+1)

	args = append(args, pageSize, offset)

	rows, err := r.db.Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query incidents: %w", err)
	}
	defer rows.Close()

	var incidents []models.Incident
	for rows.Next() {
		var inc models.Incident
		var metadataJSON []byte

		err := rows.Scan(
			&inc.ID, &inc.PodName, &inc.Namespace, &inc.ErrorType, &inc.Severity,
			&inc.LogSnippet, &inc.Summary, &inc.RootCause, &inc.Impact,
			&inc.SuggestedFix, &inc.Confidence, &metadataJSON, &inc.Source,
			&inc.CreatedAt, &inc.ResolvedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan row: %w", err)
		}

		_ = json.Unmarshal(metadataJSON, &inc.Metadata)
		incidents = append(incidents, inc)
	}

	return incidents, total, rows.Err()
}

func (r *incidentRepository) MarkResolved(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.Exec(ctx,
		"UPDATE incidents SET resolved_at = $1 WHERE id = $2",
		time.Now(), id,
	)
	if err != nil {
		return fmt.Errorf("failed to mark incident resolved: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("incident not found")
	}
	return nil
}

func (r *incidentRepository) Health(ctx context.Context) error {
	return r.db.Ping(ctx)
}
