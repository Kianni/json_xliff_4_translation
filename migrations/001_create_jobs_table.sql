CREATE TABLE IF NOT EXISTS jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    source_lang     TEXT NOT NULL,
    target_lang     TEXT NOT NULL,

    status          TEXT NOT NULL, -- e.g. 'draft', 'xliff_generated', 'mt_pretranslated', 'translated'

    source_json     JSONB NOT NULL,  -- original JSON
    translated_json JSONB,           -- reconstructed JSON from translated XLIFF (NULL until ready)

    -- Mapping/config for which JSON paths are translatable and their user tags.
    -- Suggested shape: [{ "path": "landing.hero.title", "translate": true, "tag": "Hero title" }, ...]
    config          JSONB NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
CREATE INDEX IF NOT EXISTS idx_jobs_created_at ON jobs(created_at);
