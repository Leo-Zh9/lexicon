# Translation Quality Auditor

Lexicon finds translations that would show users broken text, such as `% 1` where a file name belongs, and blocks them before release. It is a localization registry for Qt `.ts` and XLIFF 1.2 files (Go and MySQL, a Python worker, PostgreSQL + pgvector) that tracks strings across releases, so unchanged, already translated ones are not translated again. The same checks run [in your browser](https://leo-zh9.github.io/lexicon/) (nothing is uploaded) and [in your CI](docs/ci-check.md). The checks are structural: they cannot tell whether a translation means the right thing.

## What it found

- **3,816 broken translations in the releases of 23 open-source Qt apps** (24 scanned, 2,920,845 finished translations). Each was confirmed with Qt's own `lrelease` and `QTranslator`, is still used by the released code, and was unchanged on the default branch when checked. Of 104 findings read by hand, 98 were real. [Method and results](results/hunt.md).
- **97% precision** on KeePassXC 2.8.0: 163 of 168 errors were real when read by hand (one rule was tightened after the first run). [Experiment D](results/validation.md).
- **84% fewer translation requests** across 7 KeePassXC release upgrades than translating each release from scratch, with byte-identical draft exports. [Experiment A](results/incremental.md).

I filed three of the findings upstream. All three reports are closed (as of 29 December 2026):

<!-- bugs:start -->
| Project | Bug | Link | Filed | Status | Last activity |
|---|---|---|---|---|---|
| Nextcloud desktop client | 338 translations show "% 1" or "1%" instead of a file name, folder or number (Irish 212, Persian 33) | [nextcloud/desktop#11715](https://github.com/nextcloud/desktop/issues/11715) | 2026-12-15 | Closed by me (1 of 338 strings fixed upstream) | none yet |
| KeePassXC | 41 Khmer plural messages always show in English; 61 more strings show "1%", "% 1" or "٪n" instead of values | [keepassxreboot/keepassxc#14283](https://github.com/keepassxreboot/keepassxc/issues/14283) | 2026-12-15 | Closed, not planned | 2026-12-16 |
| qBittorrent | 67 translations show "% 1" or "1%" instead of torrent names, paths and numbers; 6 have broken bold tags | [qbittorrent/qBittorrent#25564](https://github.com/qbittorrent/qBittorrent/issues/25564) | 2026-12-15 | Closed by me | 2026-12-16 |
<!-- bugs:end -->

- I closed the Nextcloud and qBittorrent reports to add a live reproduction and have not reopened them. A qBittorrent contributor then replied that translators had broken the placeholders, and linked the project's translator guide.
- A KeePassXC maintainer closed that report: the fix belongs on Transifex, the project's translation platform.
- All three were filed before I had run the apps. KeePassXC and qBittorrent examples are [reproduced in the released builds](hunts/evidence) since; Nextcloud's are not.

A daily job ([scripts/bugs.py](scripts/bugs.py)) refreshes the table. "Fixed upstream" counts cited strings that now keep their placeholders on the default branch, or were removed.

## Run it

Needs Docker with Compose, `make` and `curl`.

```bash
cp .env.example .env
make up      # API and review UI on :8080, MySQL, pgvector, a worker with a mock model
make demo    # imports two releases of a small app and prints the review link
```

To check your own files without the server (Go 1.27):

```bash
go run github.com/Leo-Zh9/lexicon/cmd/lexicon@main validate path/to/translations
```

## Review UI

![Review of a modified string](docs/screenshots/review-modified.png)

## More measurements

On shipped translations of KeePassXC (8 releases, up to 45 locales) and Firefox for iOS (4 snapshots, 12 locales). The [protocol](docs/evaluation-protocol.md) was committed before any method was compared; later changes are logged at its end.

| | result |
|---|---|
| Translation memory ([B](results/retrieval.md)) | On new KeePassXC strings, hybrid retrieval (trigram + embedding) put a useful example in the top 5 for 85% of answerable ones, +4.6 points over trigram alone (95% CI +1.9 to +7.4). On Firefox no method beat trigram search. |
| Retrieved examples in the prompt ([C](results/translation.md)) | With a local 4B model (Qwen3), five examples moved 300 translations closer to what shipped: +3.1 chrF (95% CI +0.6 to +5.8). A weak model, so only the difference is meaningful. |
| Review table ([E](results/review-table.md)) | 112,590 rows: server-side paging drew the first page in 56 ms (48 KB) against 813 ms (39.9 MB) for loading everything. Each search then takes about 0.4 s across all locales. |
| Export fidelity ([F](results/fidelity.md)) | All 395 files round-trip with every field intact; 135,625 units exported through the registry matched the originals. |
| Job queue ([recovery](results/recovery.md)) | A worker killed while holding 8 leases, with 30% injected failures: a second worker finished all 291 jobs, none twice. |

## How it works

- **Versioned strings.** A string's identity (resource, context, key) is separate from its content, so importing a release classifies each string as added, modified, unchanged or removed and reuses approved translations.
- **Durable jobs.** Workers lease jobs from MySQL (`FOR UPDATE SKIP LOCKED`, expiring lease, per-claim token). A late or superseded result is refused.
- **Derived memory.** Approvals reach pgvector through a transactional outbox, and retrieved examples are rechecked against MySQL before they enter a prompt.
- **Deterministic gate.** Placeholders, Qt plural rules and markup are checked on write and again at export. Machine output is never approved automatically.

[Architecture](docs/architecture.md), [API](docs/api.md), [limitations](docs/limitations.md). There is no login: run it on a trusted network.

## Development

```bash
make test                          # Go unit tests
make up && make test-integration   # store tests against the compose MySQL
cd worker && uv run pytest tests   # worker tests (Python 3.12)
make build datasets load           # KeePassXC and Firefox iOS at pinned commits (needs gh)
```

Each `results/*.md` names the command that produced it. CI runs the tests and the quick start on every pull request and push to `main`; there is also a local [Jenkins pipeline](docs/ci.md).

The quick start uses a mock model. A local one also costs nothing: run `llama-server -m <model>.gguf --port 8085 --jinja`, set the following in `.env` and run `make up` again. The worker runs in a container, hence the host name (Docker Desktop; on Linux use an address of the host that the container can reach).

```bash
LLM_PROVIDER=openai_compatible
LLM_BASE_URL=http://host.docker.internal:8085/v1
LLM_API_STYLE=chat
LLM_MODEL=<model>
```

```
cmd/               API server, CLI, WebAssembly checker
internal/l10n      TS and XLIFF parsing, placeholders, Qt plural rules
internal/validate  validation rules
internal/store     imports, scheduling, review, jobs, export, outbox
worker/            Python worker: providers, prompts, retrieval, indexer
web/, site/        review UI; public checker page
benchmarks/        experiments A-F (results in results/)
hunts/, findings/  bug hunt over shipped translations; filed reports
```
