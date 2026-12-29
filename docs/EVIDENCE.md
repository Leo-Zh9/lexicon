# Evidence

What each capability is, where it lives, how it was measured and how to reproduce it. Numbers come from `results/`; each summary there names its raw files.

## 1. Version-aware incremental release processing

| | |
|---|---|
| Capability | a new release's source file is diffed against the previous release; approved translations of unchanged source revisions are reused, and translation is requested only for strings whose content changed or that were never translated. |
| Files | `internal/store/importer.go` (diff, similarity link for keyless TS messages, idempotent transactional import), `internal/store/workitems.go` (exact-reuse scheduling, superseding replaced jobs), `migrations/mysql/001_registry.sql` (identity vs revision tables, uniqueness constraints). |
| Commits | `40a16a4`, `cfa1c05`, `1466455`. |
| Mechanism | stable identity (resource, context, key) separate from content-hashed revisions; `release_strings` maps each release to revisions; a job is created only when no approved translation and no candidate exist for the current revision and locale; unique `(source_revision_id, locale)` on jobs makes re-imports schedule nothing twice. |
| Measurement | experiment A, 7 KeePassXC release pairs (41–43 locales) and 3 Firefox iOS pairs (12 locales); each release N fully imported, then N+1's source imported with incremental scheduling and with full reprocessing, 3 trials each. |
| Baseline → result | model requests 675,882 → 108,830 for KeePassXC (−83.9%), 73,572 → 6,685 for Firefox iOS (−90.9%); rows written −29% / −30%; draft exports byte-identical between strategies after the same upstream translations arrive. |
| Dataset | KeePassXC 2.7.6–2.8.0, Firefox iOS l10n snapshots 2026-09-24 to 2026-12-14 (`datasets/manifests/`). |
| Limitations | 81,545 of KeePassXC's remaining requests are strings untranslated in the previous release, not source changes; reuse keeps an approved translation that upstream later revised without a source change (3.1% of unchanged KeePassXC pairs); import time improves little because review rows are written either way; measured on a shared laptop. |
| Reproduce | `go build -o bin/bench-incremental ./benchmarks/incremental && ./bin/bench-incremental -trials 3` (after `make up datasets`). |

## 2. Translation memory with replay-safe index synchronization

| | |
|---|---|
| Capability | approved translations are indexed in pgvector through a transactional outbox; exact, trigram, vector and hybrid retrieval of examples for the prompt; revoked approvals and holdout releases never reach a prompt. |
| Files | `internal/store/outbox.go`, `worker/lexicon_worker/tm.py`, `worker/lexicon_worker/indexer.py`, `worker/lexicon_worker/translate.py` (verification of retrieved ids), `migrations/postgres/001_tm.sql`. |
| Commits | `a898ddc`, `70e1def`, `a81f70d`. |
| Mechanism | outbox rows written in the approval transaction; the indexer reads each translation's current state at apply time and commits its cursor with the upserts, so replays and crashes converge; `reconcile` rebuilds from MySQL; retrieved ids are rechecked against MySQL before prompting; vector search is scoped to the embedding model that wrote the entry. |
| Measurement | experiment B, memory from earlier releases, queries from a later holdout release, relevance by target-side chrF ≥ 50 (labels independent of the methods); paired bootstrap. |
| Baseline → result | KeePassXC novel strings, Recall@5: trigram 0.805, vector 0.812, hybrid 0.851 (+0.046, 95% CI +0.019 to +0.074 over trigram); MRR unchanged (~0.71). Firefox iOS: no method distinguishable from trigram. Same English text in another context had a different reference translation 9.2% (KeePassXC) and 3.4% (Firefox) of the time. Retrieval p50 0.9–8.5 ms on ~2,000 entries per locale. |
| Correctness tests | `worker/tests/test_integration.py` (revocation leaves the index, verification drops a revoked example before the index catches up, holdout translations never indexed, reconcile agrees with the outbox). |
| Limitations | relevance is a proxy; the English-only embedding model sees only the source side; exact scan only. |
| Reproduce | `benchmarks/retrieval/setup.sh`, then `worker/.venv/bin/python benchmarks/retrieval/run.py --project keepassxc-eval --eval-release 2.8.0 --memory-max-seq 5 --locales de,fr,ja,ru,es,zh_CN --out results/raw/retrieval-keepassxc.json` and `python3 benchmarks/retrieval/compare.py results/raw/retrieval-keepassxc.json`. |

## 3. Deterministic validation and release export gate

| | |
|---|---|
| Capability | placeholder (Qt and printf, including lookalikes), plural-form, inline-markup and rich-text checks on every stored translation and again at export; release exports refused with a structured report when anything is missing, stale, unapproved or invalid. |
| Files | `internal/validate/validate.go`, `internal/l10n/placeholder.go`, `internal/l10n/plural.go` (Qt's numerus rules), `internal/l10n/markup.go`, `internal/store/export.go`. |
| Commits | `7d6fc26`, `01ae269`, `1466455`. |
| Measurement | experiment D: every approved translation in KeePassXC 2.8.0 (97,633 units) and Firefox iOS 2026-12-14 (23,964); all 168 error findings read and labelled by hand; up to 300 labelled corruptions and 300 benign edits per case; export gate checked against a synthetic release with 100 edited source strings. |
| Result | user-visible defects in 107 shipped KeePassXC translations (81 distinct messages, 22 locales) (163 real findings of 168, precision 97.0%); 0 on Firefox iOS. Corruptions, frozen rules: added, lookalike and missing-plural cases 300/300, deleted placeholders 284/300 (KeePassXC) and 300/300 (Firefox), 0 of 1,200 benign edits flagged. Export gate: 100 of 100 stale strings flagged, none else. 1.6–2.1 µs per unit. |
| Limitations | structure only, not meaning; duplicated Qt placeholders are warnings by design; two rule changes and one false-positive fix came from this experiment and are reported as separate runs; labels are mine; only three of the findings were watched in the running KeePassXC app. |
| Reproduce | `go run ./benchmarks/validation`, then `python3 benchmarks/validation/labels.py`. |

## 4. Durable job queue with leases

| | |
|---|---|
| Files | `internal/store/jobs.go`, `worker/lexicon_worker/translate.py`, `benchmarks/recovery/run.sh`. |
| Commits | `a898ddc`, `c0109dd`, `70e1def`. |
| Mechanism | `SELECT … FOR UPDATE SKIP LOCKED` claims, expiring leases with per-claim tokens, attempt history, exponential backoff with jitter, idempotent completion keyed on the job, refusal of results after lease expiry or source supersession. |
| Measurement | worker killed with SIGKILL holding 8 leases under a 30% injected failure rate: 291/291 jobs done, 8/8 orphaned jobs finished by the second worker, no job completed twice, 0 machine translations approved. Integration tests cover late results, duplicate completions and superseded revisions. |
| Reproduce | `benchmarks/recovery/run.sh` (with pending jobs loaded). |

## 5. Review table at release scale

| | |
|---|---|
| Files | `web/review.html`, `web/js/review.js`, `internal/store/review.go`, `migrations/mysql/002_review_all_locales.sql`. |
| Commits | `058612e`, `622565b`. |
| Measurement | experiment E, 112,590 rows (KeePassXC 2.8.0, 45 locales), headless Chrome, 5 runs: first rows 56 ms vs 813 ms; 48 KB vs 39.9 MB; JS heap 2.2 MB vs 113 MB; search over all locales 0.39 s vs 33 ms. |
| Also | optimistic concurrency on every edit and decision (`TestReviewConcurrency`), imported strings rendered as text, filters in the URL, keyboard navigation; checked by hand in the browser (edit → approve on a shipped German defect). |
| Reproduce | `node benchmarks/review/run.mjs --project keepassxc-e --release 2.8.0 --locale "" --runs 5`. |

## 6. Format fidelity

| | |
|---|---|
| Files | `internal/l10n/ts.go`, `internal/l10n/xliff.go`, `internal/l10n/fidelity.go`, `benchmarks/fidelity/main.go`. |
| Result | 395 of 395 dataset files structurally identical after a round trip; 60 byte-identical (all `lupdate` and Xcode output), 335 Transifex files differing only in apostrophe escaping; 135,625 units exported through the registry equal to the originals; exports deterministic. |
| Reproduce | `go run ./benchmarks/fidelity`. |

## 7. CI

- Jenkins pipeline run locally from `ci/jenkins` with Configuration as Code; passed every stage on `91776df` and again on `d856546` (logs in `results/ci/`): build, unit tests, fixture round trips and rejections, containerized MySQL and pgvector with migrations, integration tests, determinism check, validation report. Reproduce: [docs/ci.md](ci.md).

- GitHub Actions (`.github/workflows/ci.yml`) runs on every pull request and push to `main`: gofmt, vet, unit and integration tests against a MySQL service, fixture round trips, the WebAssembly build, the worker tests, the README quick start with the determinism check and the index integration test on that stack, and a self-test of the translation-check action.

## 8. Bug hunt over shipped translations

| | |
|---|---|
| Capability | the validator run over the `.ts` files open-source Qt applications ship in a release, each finding confirmed with Qt's own `lrelease` and `QTranslator`, rechecked on the default branch, checked against the code at the tag with lupdate, and turned into one draft report per project for its translation platform. |
| Files | `hunts/` (`fetch.py`, `confirm/confirm.py`, `recheck.py`, `live.py`, `drafts.py`, `issue_*.py`), `cmd/lexicon/hunt.go`, line tracking in `internal/l10n`. |
| Result | 24 projects, 1,154 files, 2,920,845 finished translations; 5,623 validator errors, 5,276 shown by Qt as visible to users (rich text laid out with `QTextDocument`; plural fallbacks where the translation was English already are not counted), 5,158 still on the default branch, 3,816 distinct strings reported after excluding strings the released code no longer uses, empty sources, harmless cases and lost-bold-only markup. Read by hand: 104, of which 98 real, 5 lost bold only, 1 false positive. Four false-positive classes found during the hunt were fixed with tests before counting. |

Filed reports and their status, refreshed daily by `scripts/bugs.py`:

<!-- bugs:start -->
| Project | Bug | Link | Filed | Status | Last activity |
|---|---|---|---|---|---|
| Nextcloud desktop client | 338 translations show "% 1" or "1%" instead of a file name, folder or number (Irish 212, Persian 33) | [nextcloud/desktop#11715](https://github.com/nextcloud/desktop/issues/11715) | 2026-12-15 | Closed by me (1 of 338 strings fixed upstream) | none yet |
| KeePassXC | 41 Khmer plural messages always show in English; 61 more strings show "1%", "% 1" or "٪n" instead of values | [keepassxreboot/keepassxc#14283](https://github.com/keepassxreboot/keepassxc/issues/14283) | 2026-12-15 | Closed, not planned | 2026-12-16 |
| qBittorrent | 67 translations show "% 1" or "1%" instead of torrent names, paths and numbers; 6 have broken bold tags | [qbittorrent/qBittorrent#25564](https://github.com/qbittorrent/qBittorrent/issues/25564) | 2026-12-15 | Closed by me | 2026-12-16 |
<!-- bugs:end -->

| | |
|---|---|
| Limitations | 258 rich-text findings render close to the English or only lose bold, and are not reported; no maintainer has confirmed a report, and all three were filed before any live run (KeePassXC and qBittorrent were reproduced afterwards); the table above tracks their status. `live.py` relies on lupdate plus a text search: a message whose text survives elsewhere in the code counts as live, so those matches are read by hand before filing. |
| Live runs | Examples are reproduced in the released app on a virtual display (`ops/live/`), with window screenshots and steps in `hunts/evidence/`. Done for KeePassXC 2.8.0, qBittorrent 5.3.1, Mixxx 2.5.6, Shotcut 26.11.15, Tiled 1.12.2 and Flameshot 15.0.0. Nextcloud 35.0.6 is not reproduced live and is on hold: its strings need a signed-in, syncing client (`hunts/evidence/nextcloud/STEPS.md`). |
| Reproduce | `python3 hunts/fetch.py && ./bin/lexicon hunt`, then `confirm.py`, `recheck.py`, `live.py`, `drafts.py` as in `hunts/README.md`. |

## 9. Translation check for other projects' CI

- `action.yml` and `lexicon validate -github`: annotates each broken translation on its line in a pull request, with a report-only mode for projects that already ship defects. Usage: [ci-check.md](ci-check.md). The CI self-test runs it on clean fixtures (passes) and on planted defects (fails as expected).

## 10. In-browser checker

- `cmd/wasm` compiles the same validator and a release diff (`internal/l10n/diff.go`) to WebAssembly; `site/` is a static page that checks a dropped file or diffs two releases without uploading anything, plus a gallery of the hunt with links to each line. Tested in Chrome at desktop and phone widths. Deployed by hand with `.github/workflows/site.yml`.

## Not done

- Experiment C ran on a free local model only (Qwen3-4B-Instruct-2507, 4-bit, llama.cpp), because the project has no budget for paid APIs. It shows that retrieved examples move a weak model's translations closer to the shipped ones (+3.1 chrF, 95% CI +0.6 to +5.8; [translation.md](../results/translation.md)). It says nothing about how a frontier model would do, and no translation was read by a native speaker.

## Three strongest accomplishments

1. A localization registry that treats releases as versions. Strings have stable identities separate from content-hashed revisions; imports are transactional and idempotent; scheduling reuses approved translations of unchanged revisions; a durable MySQL job queue with leases feeds an LLM worker whose output never ships without review. On 7 KeePassXC releases it requested 84% fewer translations than reprocessing each release, with byte-identical draft exports.
2. Retrieval-augmented translation with an index that cannot drift from the source of truth. Approvals flow through a transactional outbox into pgvector; replays converge, revoked or held-out translations never reach a prompt, retrieved examples are rechecked against MySQL. Evaluated on held-out releases with method-independent labels: hybrid retrieval +4.6 points Recall@5 over trigram search on KeePassXC (95% CI 1.9–7.4), no gain on Firefox iOS.
3. Deterministic validation and a release export gate. Qt and printf placeholder semantics, Qt plural rules per locale, inline markup; exports refused with a report. It found user-visible defects in 107 of KeePassXC 2.8.0's shipped translations (81 distinct messages, 22 locales) at 97% precision, with one rule tightened after the first run (139 findings with the frozen rules), and on injected corruptions caught every added placeholder, lookalike placeholder and missing plural form (deleted placeholders: 284 of 300 in Qt files, 300 of 300 in XLIFF), with no false alarms on 1,200 benign edits.
