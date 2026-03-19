CREATE TABLE IF NOT EXISTS links (
    id BIGSERIAL PRIMARY KEY,
    short_code VARCHAR(10) NOT NULL,
    original_url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT links_short_code_key UNIQUE (short_code),
    CONSTRAINT links_original_url_key UNIQUE (original_url),
    CONSTRAINT links_short_code_format CHECK (short_code ~ '^[A-Za-z0-9_]{10}$')
);

CREATE INDEX IF NOT EXISTS idx_links_created_at ON links (created_at);
