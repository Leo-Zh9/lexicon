-- Authoritative state: projects, releases, source strings, translations,
-- review decisions, jobs and exports.

CREATE TABLE projects (
  id                BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  slug              VARCHAR(64) NOT NULL,
  name              VARCHAR(255) NOT NULL,
  source_locale     VARCHAR(32) NOT NULL DEFAULT 'en',
  placeholder_style VARCHAR(16) NULL,
  max_length_ratio  DECIMAL(4,2) NOT NULL DEFAULT 0,
  created_at        DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  UNIQUE KEY uq_projects_slug (slug)
);

CREATE TABLE project_locales (
  project_id BIGINT UNSIGNED NOT NULL,
  locale     VARCHAR(32) NOT NULL,
  PRIMARY KEY (project_id, locale),
  FOREIGN KEY (project_id) REFERENCES projects (id)
);

CREATE TABLE releases (
  id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  project_id BIGINT UNSIGNED NOT NULL,
  name       VARCHAR(128) NOT NULL,
  seq        INT NOT NULL,
  -- translations imported into a holdout release never enter the retrieval
  -- index, so evaluation references stay out of translation memory
  holdout    TINYINT(1) NOT NULL DEFAULT 0,
  created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  UNIQUE KEY uq_releases_name (project_id, name),
  UNIQUE KEY uq_releases_seq (project_id, seq),
  FOREIGN KEY (project_id) REFERENCES projects (id)
);

-- A logical localization file, e.g. keepassxc.ts, with one instance per
-- locale per release.
CREATE TABLE resources (
  id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  project_id BIGINT UNSIGNED NOT NULL,
  name       VARCHAR(255) NOT NULL,
  format     ENUM('ts','xliff') NOT NULL,
  UNIQUE KEY uq_resources_name (project_id, name),
  FOREIGN KEY (project_id) REFERENCES projects (id)
);

-- Every imported file, kept verbatim, plus its document skeleton (headers
-- and file metadata without units) for reconstruction.
CREATE TABLE release_files (
  id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  release_id  BIGINT UNSIGNED NOT NULL,
  resource_id BIGINT UNSIGNED NOT NULL,
  locale      VARCHAR(32) NOT NULL,
  role        ENUM('source','translation') NOT NULL,
  sha256      CHAR(64) NOT NULL,
  size_bytes  INT UNSIGNED NOT NULL,
  content     MEDIUMBLOB NOT NULL,
  skeleton    JSON NOT NULL,
  report      JSON NOT NULL,
  imported_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  UNIQUE KEY uq_release_files (release_id, resource_id, locale),
  FOREIGN KEY (release_id) REFERENCES releases (id),
  FOREIGN KEY (resource_id) REFERENCES resources (id)
);

-- Stable identity of a string: resource, context and key. Content lives in
-- source_revisions, so identity survives source edits where the format has
-- explicit ids.
CREATE TABLE string_identities (
  id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  project_id  BIGINT UNSIGNED NOT NULL,
  resource_id BIGINT UNSIGNED NOT NULL,
  key_hash    BINARY(32) NOT NULL,
  context     VARCHAR(512) NOT NULL,
  unit_id     VARCHAR(512) NOT NULL DEFAULT '',
  UNIQUE KEY uq_identity (resource_id, key_hash),
  FOREIGN KEY (resource_id) REFERENCES resources (id)
);

CREATE TABLE source_revisions (
  id                 BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  identity_id        BIGINT UNSIGNED NOT NULL,
  content_hash       BINARY(32) NOT NULL,
  source_text        MEDIUMTEXT NOT NULL,
  numerus            TINYINT(1) NOT NULL DEFAULT 0,
  created_release_id BIGINT UNSIGNED NOT NULL,
  created_at         DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  UNIQUE KEY uq_source_rev (identity_id, content_hash),
  FOREIGN KEY (identity_id) REFERENCES string_identities (id)
);

-- Which revision of each string a release contains, in file order.
CREATE TABLE release_strings (
  release_id           BIGINT UNSIGNED NOT NULL,
  identity_id          BIGINT UNSIGNED NOT NULL,
  source_revision_id   BIGINT UNSIGNED NOT NULL,
  resource_id          BIGINT UNSIGNED NOT NULL,
  ordinal              INT NOT NULL,
  change_kind          ENUM('added','modified','unchanged') NOT NULL,
  -- the revision this string replaced: the same identity's previous
  -- revision, or for keyless TS messages a removed message it resembles
  previous_revision_id BIGINT UNSIGNED NULL,
  meta                 JSON NOT NULL,
  PRIMARY KEY (release_id, identity_id),
  KEY ix_release_strings_order (release_id, resource_id, ordinal),
  KEY ix_release_strings_rev (source_revision_id),
  FOREIGN KEY (release_id) REFERENCES releases (id),
  FOREIGN KEY (source_revision_id) REFERENCES source_revisions (id)
);

CREATE TABLE translation_jobs (
  id                 BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  project_id         BIGINT UNSIGNED NOT NULL,
  release_id         BIGINT UNSIGNED NOT NULL,
  identity_id        BIGINT UNSIGNED NOT NULL,
  source_revision_id BIGINT UNSIGNED NOT NULL,
  locale             VARCHAR(32) NOT NULL,
  status             ENUM('pending','leased','done','failed','superseded','cancelled') NOT NULL DEFAULT 'pending',
  attempts           INT NOT NULL DEFAULT 0,
  max_attempts       INT NOT NULL DEFAULT 5,
  available_at       DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  lease_token        CHAR(32) NULL,
  lease_owner        VARCHAR(128) NULL,
  lease_expires_at   DATETIME(6) NULL,
  error_kind         VARCHAR(32) NULL,
  last_error         TEXT NULL,
  result_revision_id BIGINT UNSIGNED NULL,
  created_at         DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  updated_at         DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  finished_at        DATETIME(6) NULL,
  UNIQUE KEY uq_job (source_revision_id, locale),
  KEY ix_jobs_pending (status, available_at),
  KEY ix_jobs_lease (status, lease_expires_at),
  FOREIGN KEY (source_revision_id) REFERENCES source_revisions (id)
);

CREATE TABLE job_attempts (
  id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  job_id      BIGINT UNSIGNED NOT NULL,
  attempt     INT NOT NULL,
  worker      VARCHAR(128) NOT NULL,
  lease_token CHAR(32) NOT NULL,
  outcome     ENUM('running','done','transient','permanent','invalid_response','superseded','lease_lost','validation_failed') NOT NULL DEFAULT 'running',
  error       TEXT NULL,
  started_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  ended_at    DATETIME(6) NULL,
  KEY ix_attempts_job (job_id),
  KEY ix_attempts_ended (ended_at, outcome),
  FOREIGN KEY (job_id) REFERENCES translation_jobs (id)
);

CREATE TABLE translation_provenance (
  id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  job_id         BIGINT UNSIGNED NOT NULL,
  attempt        INT NOT NULL,
  provider       VARCHAR(64) NOT NULL,
  model          VARCHAR(128) NOT NULL,
  prompt_version VARCHAR(64) NOT NULL,
  prompt_sha256  CHAR(64) NOT NULL,
  retrieved      JSON NOT NULL,
  input_tokens   INT NOT NULL DEFAULT 0,
  output_tokens  INT NOT NULL DEFAULT 0,
  latency_ms     INT NOT NULL DEFAULT 0,
  notes          TEXT NULL,
  ambiguous      JSON NULL,
  created_at     DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  KEY ix_provenance_job (job_id),
  FOREIGN KEY (job_id) REFERENCES translation_jobs (id)
);

CREATE TABLE translation_revisions (
  id                 BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  identity_id        BIGINT UNSIGNED NOT NULL,
  source_revision_id BIGINT UNSIGNED NOT NULL,
  locale             VARCHAR(32) NOT NULL,
  forms              JSON NOT NULL,
  content_hash       BINARY(32) NOT NULL,
  origin             ENUM('imported','llm','human') NOT NULL,
  status             ENUM('candidate','approved','rejected','superseded') NOT NULL,
  job_id             BIGINT UNSIGNED NULL,
  provenance_id      BIGINT UNSIGNED NULL,
  tm_eligible        TINYINT(1) NOT NULL DEFAULT 1,
  -- per-locale unit metadata from an imported file: translator comment,
  -- target attributes
  meta               JSON NULL,
  validation         JSON NOT NULL,
  validation_status  ENUM('ok','warning','review','error') NOT NULL,
  created_by         VARCHAR(128) NOT NULL,
  created_at         DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  decided_at         DATETIME(6) NULL,
  -- at most one approved translation per source revision and locale
  approved_key       VARCHAR(64) GENERATED ALWAYS AS
                       (IF(status = 'approved', CONCAT(source_revision_id, ':', locale), NULL)) STORED,
  UNIQUE KEY uq_tr_approved (approved_key),
  UNIQUE KEY uq_tr_content (source_revision_id, locale, content_hash),
  KEY ix_tr_identity (identity_id, locale),
  FOREIGN KEY (source_revision_id) REFERENCES source_revisions (id)
);

-- Review state per release, string and locale. Derived from the tables
-- above and kept in step by the same transactions; it exists so the review
-- table can filter, sort and page with indexes.
CREATE TABLE work_items (
  release_id              BIGINT UNSIGNED NOT NULL,
  locale                  VARCHAR(32) NOT NULL,
  identity_id             BIGINT UNSIGNED NOT NULL,
  source_revision_id      BIGINT UNSIGNED NOT NULL,
  prev_revision_id        BIGINT UNSIGNED NULL,
  translation_revision_id BIGINT UNSIGNED NULL,
  status                  ENUM('missing','stale','candidate','approved','rejected') NOT NULL,
  validation_status       ENUM('none','ok','warning','review','error') NOT NULL DEFAULT 'none',
  change_kind             ENUM('added','modified','unchanged') NOT NULL,
  ordinal                 INT NOT NULL,
  context                 VARCHAR(512) NOT NULL,
  unit_id                 VARCHAR(512) NOT NULL DEFAULT '',
  source_text             TEXT NOT NULL,
  target_text             TEXT NULL,
  version                 INT UNSIGNED NOT NULL DEFAULT 1,
  updated_at              DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  PRIMARY KEY (release_id, locale, identity_id),
  KEY ix_wi_order (release_id, locale, ordinal),
  KEY ix_wi_status (release_id, locale, status, ordinal),
  KEY ix_wi_validation (release_id, locale, validation_status, ordinal),
  KEY ix_wi_updated (release_id, locale, updated_at),
  KEY ix_wi_rev (source_revision_id, locale),
  FULLTEXT KEY ft_wi_text (source_text, target_text) WITH PARSER ngram
);

CREATE TABLE review_decisions (
  id                      BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  translation_revision_id BIGINT UNSIGNED NOT NULL,
  release_id              BIGINT UNSIGNED NULL,
  decision                ENUM('approve','reject','revoke','edit','import') NOT NULL,
  reviewer                VARCHAR(128) NOT NULL,
  note                    TEXT NULL,
  created_at              DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  KEY ix_decisions_tr (translation_revision_id)
);

CREATE TABLE glossary_terms (
  id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  project_id  BIGINT UNSIGNED NOT NULL,
  locale      VARCHAR(32) NOT NULL,
  source_term VARCHAR(255) NOT NULL,
  target_term VARCHAR(255) NOT NULL,
  note        TEXT NULL,
  UNIQUE KEY uq_glossary (project_id, locale, source_term),
  FOREIGN KEY (project_id) REFERENCES projects (id)
);

CREATE TABLE export_artifacts (
  id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  release_id  BIGINT UNSIGNED NOT NULL,
  resource_id BIGINT UNSIGNED NOT NULL,
  locale      VARCHAR(32) NOT NULL,
  mode        ENUM('release','draft') NOT NULL,
  sha256      CHAR(64) NOT NULL,
  size_bytes  INT UNSIGNED NOT NULL,
  content     MEDIUMBLOB NOT NULL,
  manifest    JSON NOT NULL,
  created_at  DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  UNIQUE KEY uq_export (release_id, resource_id, locale, mode, sha256),
  FOREIGN KEY (release_id) REFERENCES releases (id)
);

-- Transactional outbox for the retrieval index. A row is written in the same
-- transaction as every approval change; the indexer replays rows in id order
-- and reads current approval state at replay time.
CREATE TABLE tm_outbox (
  id                      BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  translation_revision_id BIGINT UNSIGNED NOT NULL,
  event                   ENUM('approved','revoked','superseded') NOT NULL,
  created_at              DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6)
);

-- Last outbox id each consumer reported as applied; used for lag metrics.
-- The consumer's own cursor lives with the index it maintains.
CREATE TABLE tm_consumers (
  consumer      VARCHAR(64) PRIMARY KEY,
  last_event_id BIGINT UNSIGNED NOT NULL,
  updated_at    DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6)
);
