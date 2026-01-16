CREATE TABLE IF NOT EXISTS xliff_files (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id     UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL,  -- 'source', 'mt_pretranslated', 'human_final'
    content    TEXT NOT NULL,  -- full XLIFF 2.2 XML text
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_xliff_files_job_id ON xliff_files(job_id);
CREATE INDEX IF NOT EXISTS idx_xliff_files_kind ON xliff_files(job_id, kind);
