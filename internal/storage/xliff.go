package storage

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// XLIFFFile represents an XLIFF file stored in the database.
type XLIFFFile struct {
	ID        uuid.UUID `json:"id"`
	JobID     uuid.UUID `json:"job_id"`
	Kind      string    `json:"kind"` // 'source', 'mt_pretranslated', 'human_final'
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// SaveXLIFFFile saves an XLIFF file to the database.
func (db *DB) SaveXLIFFFile(ctx context.Context, jobID uuid.UUID, kind, content string) (*XLIFFFile, error) {
	var xliff XLIFFFile
	err := db.pool.QueryRow(ctx,
		`INSERT INTO xliff_files (job_id, kind, content)
		 VALUES ($1, $2, $3)
		 RETURNING id, job_id, kind, content, created_at`,
		jobID, kind, content,
	).Scan(&xliff.ID, &xliff.JobID, &xliff.Kind, &xliff.Content, &xliff.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &xliff, nil
}

// GetXLIFFFile retrieves an XLIFF file by job ID and kind.
func (db *DB) GetXLIFFFile(ctx context.Context, jobID uuid.UUID, kind string) (*XLIFFFile, error) {
	var xliff XLIFFFile
	err := db.pool.QueryRow(ctx,
		`SELECT id, job_id, kind, content, created_at
		 FROM xliff_files WHERE job_id = $1 AND kind = $2
		 ORDER BY created_at DESC LIMIT 1`,
		jobID, kind,
	).Scan(&xliff.ID, &xliff.JobID, &xliff.Kind, &xliff.Content, &xliff.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &xliff, nil
}
