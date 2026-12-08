-- Documentation multilingual categories and article translations.
-- Supports 9 site locales with background translation queue and full-text search per locale.

ALTER TABLE docs_categories ADD COLUMN IF NOT EXISTS name_i18n JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE docs_articles ADD COLUMN IF NOT EXISTS locale TEXT NOT NULL DEFAULT '';
ALTER TABLE docs_publications ADD COLUMN IF NOT EXISTS locale TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS docs_translations (
    article_id BIGINT NOT NULL REFERENCES docs_articles(id) ON DELETE CASCADE,
    locale TEXT NOT NULL,
    source_hash TEXT NOT NULL,
    title VARCHAR(160) NOT NULL DEFAULT '',
    description VARCHAR(320) NOT NULL DEFAULT '',
    markdown TEXT NOT NULL DEFAULT '',
    seo_title VARCHAR(160) NOT NULL DEFAULT '',
    seo_description VARCHAR(320) NOT NULL DEFAULT '',
    image_ids UUID[] NOT NULL DEFAULT '{}',
    state TEXT NOT NULL DEFAULT 'queued' CHECK (state IN ('queued', 'running', 'ready', 'failed', 'stale')),
    last_error TEXT NOT NULL DEFAULT '',
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    claim_token UUID,
    lease_until TIMESTAMPTZ,
    PRIMARY KEY (article_id, locale)
);

CREATE INDEX IF NOT EXISTS docs_translations_queue_idx
    ON docs_translations (next_attempt_at, article_id, locale)
    WHERE state IN ('queued', 'running');

-- Hold live published translations independently while fresh translations are generated.
CREATE TABLE IF NOT EXISTS docs_translation_publications (
    article_id BIGINT NOT NULL REFERENCES docs_publications(article_id) ON DELETE CASCADE,
    locale TEXT NOT NULL,
    title VARCHAR(160) NOT NULL,
    description VARCHAR(320) NOT NULL,
    markdown TEXT NOT NULL,
    seo_title VARCHAR(160) NOT NULL DEFAULT '',
    seo_description VARCHAR(320) NOT NULL DEFAULT '',
    image_ids UUID[] NOT NULL DEFAULT '{}',
    published_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    search_vector TSVECTOR GENERATED ALWAYS AS (
        setweight(to_tsvector('simple'::regconfig, title), 'A') ||
        setweight(to_tsvector('simple'::regconfig, description), 'B') ||
        to_tsvector('simple'::regconfig, markdown)
    ) STORED,
    PRIMARY KEY (article_id, locale)
);

CREATE INDEX IF NOT EXISTS docs_translation_publications_search
    ON docs_translation_publications USING GIN (search_vector);
