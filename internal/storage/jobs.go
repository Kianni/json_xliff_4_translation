package storage

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Job represents a localization job.
type Job struct {
	ID             uuid.UUID       `json:"id"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	SourceLang     string          `json:"source_lang"`
	TargetLang     string          `json:"target_lang"`
	Status         string          `json:"status"`
	SourceJSON     json.RawMessage `json:"source_json"`
	TranslatedJSON json.RawMessage `json:"translated_json,omitempty"`
	Config         json.RawMessage `json:"config"`
}

// PathConfig represents a single path configuration entry.
type PathConfig struct {
	Path      string `json:"path"`
	Translate bool   `json:"translate"`
	Tag       string `json:"tag,omitempty"`
}

// CreateJob creates a new job.
func (db *DB) CreateJob(ctx context.Context, sourceLang, targetLang string, sourceJSON, config json.RawMessage) (*Job, error) {
	var job Job
	err := db.pool.QueryRow(ctx,
		`INSERT INTO jobs (source_lang, target_lang, status, source_json, config)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at, updated_at, source_lang, target_lang, status, source_json, translated_json, config`,
		sourceLang, targetLang, "draft", sourceJSON, config,
	).Scan(
		&job.ID, &job.CreatedAt, &job.UpdatedAt,
		&job.SourceLang, &job.TargetLang, &job.Status,
		&job.SourceJSON, &job.TranslatedJSON, &job.Config,
	)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

// GetJob retrieves a job by ID.
func (db *DB) GetJob(ctx context.Context, id uuid.UUID) (*Job, error) {
	var job Job
	err := db.pool.QueryRow(ctx,
		`SELECT id, created_at, updated_at, source_lang, target_lang, status, source_json, translated_json, config
		 FROM jobs WHERE id = $1`,
		id,
	).Scan(
		&job.ID, &job.CreatedAt, &job.UpdatedAt,
		&job.SourceLang, &job.TargetLang, &job.Status,
		&job.SourceJSON, &job.TranslatedJSON, &job.Config,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &job, nil
}

// ListJobs retrieves all jobs ordered by created_at DESC.
func (db *DB) ListJobs(ctx context.Context) ([]*Job, error) {
	rows, err := db.pool.Query(ctx,
		`SELECT id, created_at, updated_at, source_lang, target_lang, status, source_json, translated_json, config
		 FROM jobs ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*Job
	for rows.Next() {
		var job Job
		err := rows.Scan(
			&job.ID, &job.CreatedAt, &job.UpdatedAt,
			&job.SourceLang, &job.TargetLang, &job.Status,
			&job.SourceJSON, &job.TranslatedJSON, &job.Config,
		)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, &job)
	}
	return jobs, rows.Err()
}

// UpdateJobConfig updates the config for a job.
func (db *DB) UpdateJobConfig(ctx context.Context, id uuid.UUID, config json.RawMessage) error {
	_, err := db.pool.Exec(ctx,
		`UPDATE jobs SET config = $1, updated_at = now() WHERE id = $2`,
		config, id,
	)
	return err
}

// UpdateJobStatus updates the status of a job.
func (db *DB) UpdateJobStatus(ctx context.Context, id uuid.UUID, status string) error {
	_, err := db.pool.Exec(ctx,
		`UPDATE jobs SET status = $1, updated_at = now() WHERE id = $2`,
		status, id,
	)
	return err
}

// UpdateJobTranslatedJSON updates the translated JSON for a job.
func (db *DB) UpdateJobTranslatedJSON(ctx context.Context, id uuid.UUID, translatedJSON json.RawMessage) error {
	_, err := db.pool.Exec(ctx,
		`UPDATE jobs SET translated_json = $1, updated_at = now() WHERE id = $2`,
		translatedJSON, id,
	)
	return err
}
