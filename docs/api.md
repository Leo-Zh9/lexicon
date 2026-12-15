# API

JSON over HTTP, served by `cmd/api`. `:project` is a project slug and `:release` a release name.

## Projects and releases

| Method | Path | |
|---|---|---|
| GET | `/api/projects` | projects with their target locales |
| POST | `/api/projects` | `{slug, name, source_locale, placeholder_style?, max_length_ratio?}`; `placeholder_style` is `qt` or `printf`, default from the file format |
| GET | `/api/projects/:project/releases` | releases in order |
| POST | `/api/projects/:project/releases` | `{name, holdout?}`; holdout releases never feed translation memory |

## Files

`POST /api/projects/:project/releases/:release/files?resource=&locale=&role=&strategy=&schedule=`

Body: the file, raw or as multipart field `file`, up to 16 MB. `role` is `source` or `translation` (default: `source` when `locale` is the project's source locale). Returns the import report: units, changes against the previous release, jobs scheduled and reused, translations approved or left as candidates, unmatched units, rows written by table, duration.

```bash
curl -X POST "localhost:8080/api/projects/demo/releases/1.0/files?resource=demo.ts&locale=en" --data-binary @fixtures/ts/demo_en.ts
```

Errors: 400 with a structured parse error (`xml_syntax`, `unsupported_structure`, `dtd_rejected`, `too_large`, `duplicate_unit`, `invalid_encoding`) or a bad parameter; 409 when the release already has different content for that resource and locale, or when translations arrive before their source file.

`POST /api/projects/:project/releases/:release/schedule?strategy=` re-runs scheduling for a release.

## Review

| Method | Path | |
|---|---|---|
| GET | `/api/projects/:project/releases/:release/review` | DataTables server-side protocol; filters `locale` (empty for all), `status`, `validation`, `change`, `search[value]`; `Server-Timing` header carries the query time |
| GET | `/api/projects/:project/releases/:release/review/item?locale=&identity=` | one row with comments, previous version, every candidate with validation and provenance, retrieved examples, job state |
| POST | `/api/projects/:project/review/edit` | `{release_id, locale, identity_id, source_revision_id, version, forms}` stores a reviewer's translation as a candidate |
| POST | `/api/projects/:project/review/decide` | `{decision: approve|reject|revoke, items: [{release_id, locale, identity_id, source_revision_id, translation_revision_id, version}]}`, up to 500 items, each decided in its own transaction |
| GET | `/api/projects/:project/releases/:release/review/all` | every row at once; the benchmark baseline only |

Edits and decisions are refused per item with a reason: `stale_version` (the row changed since the reviewer loaded it), `source_changed`, `translation_not_for_this_revision`, `validation_errors`, `not_a_candidate`, `not_approved`. The reviewer name comes from an `X-Reviewer` header.

## Export and validation

| Method | Path | |
|---|---|---|
| GET | `/api/projects/:project/releases/:release/validation?resource=&locale=` | the export gate's report without building a file |
| GET | `/api/projects/:project/releases/:release/export?resource=&locale=&mode=` | `mode=release` (default) returns the file, or 422 with the report when blocked; `mode=draft` always returns a file; `X-Artifact-SHA256` header |
| GET | `/api/projects/:project/releases/:release/artifacts` | stored exports |
| GET | `/api/projects/:project/releases/:release/stats` | dashboard numbers |
| GET/POST | `/api/projects/:project/glossary` | `{locale, source, target, note?}` |

Report issues carry the string identity, source revision, translation revision, rule, severity and message.

## Worker endpoints

Under `/internal`, all requiring `X-Worker-Token`:

| Method | Path | |
|---|---|---|
| POST | `/internal/jobs/claim` | `{worker, limit, lease_seconds}` returns jobs with everything the prompt needs and a lease token |
| POST | `/internal/jobs/:id/heartbeat` | `{token, lease_seconds}` |
| POST | `/internal/jobs/:id/result` | `{token, forms, notes, ambiguous_terms, provider, model, prompt_version, prompt_sha256, retrieved, input_tokens, output_tokens, latency_ms}`; 409 `lease_lost`, `superseded` or `cancelled` |
| POST | `/internal/jobs/:id/fail` | `{token, kind: transient|permanent|invalid_response, error}` |
| GET | `/internal/outbox?after=&limit=` | approval events with the translation's current state |
| POST | `/internal/outbox/ack` | `{consumer, last_event_id}` |
| GET | `/internal/tm/approved?after=&limit=` | every index-eligible approved translation, for reconciliation |
| POST | `/internal/tm/verify` | `{ids}` returns the ids still approved and eligible |

## Operations

`/healthz` (process up), `/readyz` (MySQL reachable and no pending migration), `/metrics` (Prometheus).
