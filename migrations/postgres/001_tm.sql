-- Derived retrieval index. Rebuildable from MySQL; never consulted for
-- approval state.
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE tm_entries (
  translation_revision_id BIGINT PRIMARY KEY,
  project_id              BIGINT NOT NULL,
  locale                  TEXT NOT NULL,
  identity_id             BIGINT NOT NULL,
  source_revision_id      BIGINT NOT NULL,
  release_seq             INT NOT NULL,
  context                 TEXT NOT NULL,
  comment                 TEXT NOT NULL DEFAULT '',
  source_text             TEXT NOT NULL,
  target_forms            JSONB NOT NULL,
  numerus                 BOOLEAN NOT NULL DEFAULT FALSE,
  embedding               vector(384) NOT NULL,
  embedding_model         TEXT NOT NULL,
  outbox_event_id         BIGINT NOT NULL,
  indexed_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ix_tm_scope ON tm_entries (project_id, locale);
CREATE INDEX ix_tm_source_hash ON tm_entries (project_id, locale, md5(source_text));
CREATE INDEX ix_tm_trgm ON tm_entries USING gin (source_text gin_trgm_ops);

-- Consumer cursor, committed in the same transaction as the upserts it
-- covers.
CREATE TABLE tm_sync (
  consumer      TEXT PRIMARY KEY,
  last_event_id BIGINT NOT NULL,
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
