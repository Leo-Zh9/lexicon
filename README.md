# Translation Quality Auditor

Check your translations in the browser at [leo-zh9.github.io/lexicon](https://leo-zh9.github.io/lexicon/): drop a Qt `.ts` or XLIFF file, or two releases of it. Nothing is uploaded.

Lexicon is a localization registry for software that ships translated UI release after release. It imports Qt Linguist TS and XLIFF 1.2 files into versioned source strings, asks for translation only where a string's source actually changed, drafts candidates with an LLM and approved translation memory, and blocks any export that would ship a missing, stale or structurally broken translation.

Go/Gin API over MySQL (authoritative state), a Python worker for retrieval and model calls, PostgreSQL + pgvector as a derived translation memory, a jQuery/DataTables review UI, Docker Compose, and a Jenkins pipeline.

![Review of a modified string](docs/screenshots/review-modified.png)

## Bugs found

Every report I have filed from the hunt. Counts are strings that the released code still uses, that look wrong on screen, and that were unchanged on the default branch when filed. A daily job (`scripts/bugs.py`, [.github/workflows/bugs.yml](.github/workflows/bugs.yml)) refreshes the status from GitHub and from the projects' translation files.

<!-- bugs:start -->
| Project | Bug | Link | Filed | Status | Last activity |
|---|---|---|---|---|---|
| Nextcloud desktop client | 338 translations show "% 1" or "1%" instead of a file name, folder or number (Irish 212, Persian 33) | [nextcloud/desktop#11715](https://github.com/nextcloud/desktop/issues/11715) | 2026-12-15 | Closed by me (1 of 338 strings fixed upstream) | none yet |
| KeePassXC | 41 Khmer plural messages always show in English; 61 more strings show "1%", "% 1" or "٪n" instead of values | [keepassxreboot/keepassxc#14283](https://github.com/keepassxreboot/keepassxc/issues/14283) | 2026-12-15 | Closed, not planned | 2026-12-16 |
| qBittorrent | 67 translations show "% 1" or "1%" instead of torrent names, paths and numbers; 6 have broken bold tags | [qbittorrent/qBittorrent#25564](https://github.com/qbittorrent/qBittorrent/issues/25564) | 2026-12-15 | Closed by me | 2026-12-16 |
<!-- bugs:end -->

I closed the Nextcloud and qBittorrent reports myself and will reopen them with a reproduction in the running app and screenshots. GitHub doesn't show whether a maintainer has read an issue, so "Awaiting response" and "Maintainer replied" stand in for that. "Fixed upstream" counts cited strings whose translation on the default branch now keeps its placeholders, or that were removed. The reports are in [findings/bugs.json](findings/bugs.json).

## What it found in shipped translations

I pointed the validator at the translation files 24 open-source Qt applications ship in a release: 1,154 files, 2,920,845 finished translations. Every finding was then compiled with Qt's own `lrelease` and looked up through `QTranslator` the way the app does, and rich text was laid out with `QTextDocument`. 3,820 translated strings in those releases show users a raw placeholder (`% 1`, `1%`, `٪1`, `$1`, `%n`), lose a value, or fall back to English, are still used by the released code (checked with `lupdate` against the source at the tag), and were still the same on each project's default branch. Of 104 findings I read by hand, 98 were real, 5 only lost bold text (no longer reported) and 1 was a false positive. Details and every false positive found on the way: [results/hunt.md](results/hunt.md).

<!-- table:start -->
| project | release | strings | languages |
|---|---|---|---|
| QGIS | final-3_44_16 | 2,597 | 33 |
| Nextcloud desktop client | v35.0.6 | 338 | 34 |
| FreeCAD | 26.3 | 229 | 18 |
| KeePassXC | 2.8.0 | 102 | 19 |
| Mixxx | 2.5.6 | 104 | 26 |
| MuseScore | v4.7.8 | 59 | 23 |
| qBittorrent | release-5.3.1 | 73 | 25 |
| Shotcut | v26.11.15 | 74 | 16 |
| Mumble | v1.5.939 | 68 | 13 |
| PCSX2 | v2.8.2 | 34 | 15 |
| Tiled | v1.12.2 | 43 | 8 |
| Flameshot | v15.0.0 | 23 | 6 |
| Nheko | v0.12.1 | 15 | 11 |
| TeXstudio | 4.9.10 | 13 | 8 |
| Mudlet | Mudlet-5.1.2 | 14 | 6 |
| qTox | v1.17.6 | 7 | 4 |
| Sigil | 2.8.6 | 3 | 3 |
| CopyQ | v17.0.0 | 7 | 7 |
| PCManFM-Qt | 2.5.0 | 7 | 3 |
| Hydrogen | 1.2.7 | 3 | 3 |
| LXQt panel | 2.5.1 | 1 | 1 |
| DuckStation | latest | 1 | 1 |
| LXQt runner | 2.5.0 | 1 | 1 |
<!-- table:end -->

These projects fix translations on Transifex, Weblate or Crowdin rather than in pull requests; one draft report per project is in [hunts/reports](hunts/reports). Before a report is filed I check each string against the code at the tag (the code still uses it, the language can be selected, and users would see the difference), then reproduce the examples in the released app. Screenshots and steps are in [hunts/evidence](hunts/evidence).

## What it measured on real releases

All numbers come from runs on two open-source projects' shipped translations: KeePassXC (Qt TS, 8 releases, up to 45 locales) and Firefox for iOS (XLIFF, 4 snapshots, 12 locales). The protocol was committed before any method was compared ([docs/evaluation-protocol.md](docs/evaluation-protocol.md)), with every later change logged at its end.

| | result |
|---|---|
| Incremental releases ([A](results/incremental.md)) | Across 7 KeePassXC release pairs, version-aware scheduling queued 108,830 translation requests where full reprocessing queued 675,882: 84% fewer model calls, with byte-identical draft exports once the same translations arrived. Firefox iOS: 91% fewer. |
| Translation memory ([B](results/retrieval.md)) | On KeePassXC strings not seen in earlier releases, hybrid retrieval (trigram + embedding, reciprocal rank fusion) found a useful approved example in the top 5 for 85% of answerable strings, +4.6 points over trigram search alone (95% CI +1.9 to +7.4). On Firefox iOS no method beat trigram search. |
| Translation with retrieved examples ([C](results/translation.md)) | With a free local model (Qwen3-4B, 4-bit, llama.cpp), adding five retrieved examples to the prompt moved translations of 300 new KeePassXC strings closer to what its translators shipped: +3.1 chrF over the same prompt without them (95% CI +0.6 to +5.8), clearest for German (+5.0). Context and glossary alone made no measurable difference. A 4B model is weak, so I read the difference between prompts on the same model and not much into the absolute score. |
| Validation ([D](results/validation.md)) | In KeePassXC 2.8.0's shipped files the validator found user-visible defects in 107 translations (81 distinct messages, 22 locales): placeholders written as `٪1`, `1%` or `$1` that Qt never fills, dropped values, missing plural forms, broken rich text. Of its 168 findings, 163 were real when read by hand (97% precision); these use a rule tightened after this experiment's first run, which found 139 with the frozen rules. On labelled corruptions, with the rules as frozen, it caught every added placeholder, lookalike placeholder and missing plural form (300 of 300 each), and flagged none of 1,200 benign edits. |
| Review table ([E](results/review-table.md)) | One release with 112,590 rows across 45 locales: server-side DataTables drew the first page in 56 ms with a 48 KB response, against 813 ms and 39.9 MB for loading every row into the browser. Each search then costs a database round trip (0.4 s over all locales). |
| Export fidelity ([F](results/fidelity.md)) | All 395 dataset files round-trip with every unit field intact; the 60 written by `lupdate` and Xcode are byte-identical, the 335 written by Transifex differ only in apostrophe escaping. 135,625 units exported through the registry matched the originals field for field. |
| Job queue ([recovery](results/recovery.md)) | 291 jobs, 30% injected failures, one worker killed with SIGKILL while holding 8 leases: a second worker picked up all 8 once the leases expired, all 291 jobs finished, no job completed twice, nothing was approved without a reviewer. |

## How it works

- Strings are versioned. A string's identity (resource, context, key) is separate from its content. Each release records which revision of each string it contains, so importing release N+1 classifies every string as added, modified, unchanged or removed, and reuses approved translations of unchanged revisions. Identical English text in two contexts stays two strings.
- Imports are idempotent and transactional: one transaction per file; the same file twice writes nothing; different content for an existing release is refused. The original file is kept verbatim.
- Jobs are leased from MySQL. Workers claim jobs with `FOR UPDATE SKIP LOCKED`, an expiring lease and a per-claim token. A result is stored only while the lease and the source revision are current. Transient failures back off exponentially; permanent ones fail.
- The translation memory is a derived index. Approvals go to a transactional outbox; the indexer applies each event using the translation's state at read time, so replays converge. Holdout releases never enter it. Retrieved examples are rechecked against MySQL before they reach a prompt.
- Model output is structured. A versioned prompt keeps imported text in a data block; the model must return JSON matching a schema; provenance (model, prompt hash, retrieved ids, tokens, latency) is stored with each candidate. Machine output is never approved automatically.
- Validation is deterministic. It checks Qt and printf placeholders (including lookalikes), Qt plural rules per locale, XLIFF inline markup and rich text on every write and again at export. Errors block approval and export; review items and warnings do not.
- The review UI uses server-side DataTables with filters kept in the URL, bulk approve/reject, inline editing of each plural form, a diff against the previous source revision, retrieved examples, keyboard navigation. Every decision carries the row version it was made on; stale ones are refused.
- Exports are deterministic, with a manifest and SHA-256, and both services expose Prometheus metrics.

More in [docs/architecture.md](docs/architecture.md); API in [docs/api.md](docs/api.md); limitations in [docs/limitations.md](docs/limitations.md).

## Quick start

Needs Docker (Docker Desktop or Colima), Go 1.27, Python 3.12 with [uv](https://docs.astral.sh/uv/), and `gh` for dataset acquisition.

```bash
cp .env.example .env
docker compose up -d --build          # MySQL, pgvector, migrations, API on :8080, worker (mock model)
make build
```

Import the demo files and open the review UI:

```bash
curl -X POST localhost:8080/api/projects -d '{"slug":"demo","name":"Demo"}'
curl -X POST localhost:8080/api/projects/demo/releases -d '{"name":"1.0"}'
curl -X POST "localhost:8080/api/projects/demo/releases/1.0/files?resource=demo.ts&locale=en" --data-binary @fixtures/ts/demo_en.ts
curl -X POST "localhost:8080/api/projects/demo/releases/1.0/files?resource=demo.ts&locale=de" --data-binary @fixtures/ts/demo_de.ts
open "http://localhost:8080/review?project=demo&release=1.0&locale=de"
```

Real data and the benchmarks:

```bash
make datasets                          # KeePassXC and Firefox iOS at pinned commits into datasets/cache (not redistributed)
make load                              # every KeePassXC release through the API
make test && make test-integration     # unit tests; integration tests against the compose MySQL
```

Each `results/*.md` file names the command that produced it. To use a real model for free, serve one locally (`llama-server -m <model>.gguf --port 8085 --jinja`) and set `LLM_PROVIDER=openai_compatible`, `LLM_BASE_URL=http://127.0.0.1:8085/v1`, `LLM_API_STYLE=chat` and `LLM_MODEL` in `.env`; a hosted API works the same way with its own URL and `LLM_API_KEY`. CI: [docs/ci.md](docs/ci.md).

## Layout

```
cmd/api            API server and migrations
cmd/lexicon        CLI: round trip, validate, dataset loading
internal/l10n      TS and XLIFF parsing and writing, placeholders, Qt plural rules
internal/validate  validation rules
internal/store     imports, scheduling, review, jobs, export, outbox
internal/api       HTTP handlers
worker/            Python worker: providers, prompts, retrieval, indexer
web/               review UI and dashboard
migrations/        MySQL and PostgreSQL schema
datasets/          acquisition script and manifests
benchmarks/        experiments A–F
results/           outputs and summaries
ci/, Jenkinsfile   local Jenkins and pipeline
cmd/wasm, site/    the in-browser checker and the public page
hunts/             the bug hunt over shipped translations, with live-run evidence
findings/          filed reports (bugs.json), read by scripts/bugs.py
ops/live/          containers for running released apps on a virtual display
```
