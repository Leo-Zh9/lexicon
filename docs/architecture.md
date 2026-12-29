# Architecture

```
localization files ──> Go API (Gin) ──> MySQL: registry, jobs, outbox ──> review UI (DataTables)
                          │    ▲                  │                          │
                          │    │ claim / result   │ outbox                   │ approve / reject / edit
                          │    │                  ▼                          ▼
                          │  Python worker ──> PostgreSQL + pgvector (derived translation memory)
                          │    │
                          │    └──> LLM provider (mock, or OpenAI-compatible: xAI Grok)
                          ▼
                 validation + export gate ──> TS / XLIFF artifact + manifest
```

Four parts, each with one job:

- **Go API** (`cmd/api`, `internal/`): parses files, owns every write to MySQL, schedules and leases jobs, validates content, runs review decisions and exports, serves the UI and `/metrics`.
- **Python worker** (`worker/`): claims jobs over HTTP, retrieves examples from pgvector, builds the prompt, calls the model, checks the response schema, posts the candidate back. Also keeps the index in step with the outbox.
- **MySQL**: the only source of truth for projects, releases, strings, translations, approvals, jobs and audit history.
- **PostgreSQL + pgvector**: approved translation examples with embeddings. Rebuildable from MySQL at any time (`python -m lexicon_worker reconcile`).

I kept the worker off MySQL. It talks to the API, so job state transitions, validation and approval rules exist in one codebase, and the worker can be restarted, scaled or replaced without touching the schema.

## Data model

`migrations/mysql/001_registry.sql`.

- `string_identities`: a string's stable identity: resource, context and key. For Qt TS without `id` the key is source text plus disambiguation comment, the same key Qt uses. For XLIFF it is file plus `trans-unit id`. Identical English text in two contexts is two identities.
- `source_revisions`: content of an identity, unique per content hash. The hash covers source text and the plural flag only; comments and locations are metadata kept per release in `release_strings.meta`, so moving a string or editing a developer comment does not invalidate its translations.
- `release_strings`: which revision of each identity a release contains, in file order, with `change_kind` (added / modified / unchanged) and the revision it replaced.
- `translation_revisions`: every translation ever stored, with origin (imported / llm / human), status (candidate / approved / rejected / superseded), validation result and provenance. A generated column with a unique index allows at most one approved translation per source revision and locale.
- `work_items`: review state per release, locale and string. Derived from the tables above in the same transactions; it exists so the review table filters, sorts and pages with indexes. Every change bumps `version`, which the UI sends back with decisions.
- `translation_jobs`, `job_attempts`, `translation_provenance`: the queue, every attempt with its outcome, and what produced each machine candidate (provider, model, prompt version and hash, retrieved example ids, tokens, latency).
- `tm_outbox`, `tm_consumers`: approval changes for the index, and how far each consumer has applied them.
- `release_files`, `export_artifacts`: every imported file verbatim with its parsed skeleton, and every export with its manifest and checksum.

## Release import

One transaction per file. Importing the same bytes again returns the stored report and writes nothing; different bytes for the same release, resource and locale are refused, since a release's content does not change.

A source file is diffed against the previous release that has the same resource: unchanged when the identity's revision is the same, modified when the identity exists with another revision, added otherwise. Qt TS messages without ids change identity when their text changes, so an added message is linked to a removed one in the same context when their character-trigram similarity is at least 0.7; it is then shown as modified with the old text and its approved translation next to it.

Scheduling then looks at each string and target locale. A job is created only when no approved translation and no candidate exist for the current revision; approved translations of an unchanged revision are reused as they are. Jobs for revisions the new release replaced are superseded. `strategy=full` skips the check and queues everything, as a pipeline without version awareness would; it exists for the benchmark.

A translation file adds translations only for strings in the release. Finished TS messages and XLIFF targets without a `needs-*` state count as approved by upstream; unfinished ones become candidates. Messages not in the source file are counted in the import report, and the original file stays in `release_files`.

## Jobs

`SELECT … FOR UPDATE SKIP LOCKED` claims pending jobs whose backoff has passed and leased jobs whose lease expired. Each claim gets a new random token and an attempt row. A result is stored only if the token is still the current one, the lease has not expired, the job's source revision is still the latest release's, and no approved translation appeared meanwhile. Otherwise the API answers 409 and the worker drops its result.

Failures are classified by the worker: transient (rate limits, 5xx, timeouts) and invalid model responses are retried with exponential backoff and jitter (2 s doubling, capped at 10 minutes, five attempts); permanent errors fail the job at once. A completion retried after a lost response returns the translation already stored for that attempt, and a second completion of a job that is already done is refused, so each job stores at most one candidate per time it is queued. A pair that still needs work after its job failed, was cancelled, or produced a candidate the reviewer rejected is queued again the next time the release is scheduled. The model call itself can still happen twice after an ambiguous failure: xAI's documentation describes no idempotency key, so the second call is paid for and its result dropped.

Machine candidates are never approved automatically. A reviewer's own edit cancels any pending or running job for that string, so a late model result cannot replace it. A person approves them in the review UI, one by one or in bulk; candidates with blocking validation errors cannot be approved.

## Translation memory

Exact reuse happens in MySQL at scheduling time and needs no embedding or model call. For everything else the worker searches pgvector for approved examples in the same project and target locale: exact text, lexical (`pg_trgm`), vector (cosine over `BAAI/bge-small-en-v1.5` embeddings, exact scan) or hybrid (reciprocal rank fusion). Retrieved ids are then checked against MySQL, and examples no longer approved are dropped before the prompt is built. Retrieved examples are prompt context only; similar text in another screen can need different words.

The outbox carries events, not data: the indexer reads each translation's current state when it applies an event. Replaying old events, applying them twice or applying a batch again after a crash all converge on the current state. The index cursor commits in the same PostgreSQL transaction as the upserts. Translations imported into a holdout release are never eligible, which keeps evaluation references out of the memory. `reconcile` compares the whole index with MySQL and fixes any difference.

I measured exact search only. The largest per-locale memory in the evaluation is a few thousand entries, where an exact scan answers in a few milliseconds; an HNSW index would add recall loss and tuning for no measured gain at this size.

## Prompts

`worker/lexicon_worker/prompts/translate_v1.md`, version `translate-v1`. Imported strings and retrieved examples go into a JSON block after a rule saying that block is data. The model must return JSON matching a schema (one entry per plural form, notes, ambiguous terms); anything else is an invalid response. Self-reported confidence is not asked for.

## Validation

`internal/validate`, independent of the model, run on every stored translation and again at export:

- errors (block approval and export): missing, extra or retyped placeholders (Qt `%1 %L1 %n`, printf `%@ %1$d`), lookalikes such as `٪1` or `1%`, an unescaped `%` that printf reads as a specifier (`100% fertig` for `100%% done`), a plural form without `%n` where the form covers more than one number, empty forms, too few plural forms for the locale's Qt rule, malformed XLIFF inline markup or changed inline ids, unbalanced rich text, invalid locale;
- review (a person decides): more plural forms than Qt uses, rich-text tags that differ, glossary terms not used;
- warnings: placeholder multiplicity in Qt, another placeholder missing from a plural form that covers one number, whitespace, line breaks, length.

Reordering positional placeholders is allowed. A plural form that covers exactly one number may leave out the count, following Qt's own rule.

## Export

`GET /api/projects/:p/releases/:r/export?resource=&locale=&mode=release|draft`. Release mode builds the file only when every string has an approved translation of its current revision and no blocking issue; otherwise it returns 422 with the report. Draft mode always builds, marking the rest unfinished. The same state always produces the same bytes. Every export is stored with its SHA-256 and a manifest (release, counts, source file hash, hash of the approved translation ids). Obsolete messages are not part of release exports.

## Access

There is no login: the API and UI are meant for a trusted network. State-changing requests that carry a browser `Origin` from another site are refused, so a page open in the reviewer's browser cannot post approvals. Worker endpoints need a shared token.

## Observability

JSON logs with project, release and job ids; no request bodies, tokens or string content. Prometheus metrics on the API (`/metrics`: request latency, import duration, units by change kind, scheduling outcomes, job results, export results, queue depth and age, attempt outcomes, outbox lag, validation errors by rule) and the worker (`:9100`: jobs by outcome, provider latency, tokens, retrieval latency, dropped examples, index events). `/readyz` checks MySQL and pending migrations.
