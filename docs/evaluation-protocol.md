# Evaluation protocol

Written and committed before any method was compared. Changes after that point are listed at the end with the reason; none may be made to improve a result.

## Datasets

From `datasets/manifests/` (pinned commits, sha256 per file, not redistributed):

- **KeePassXC**, Qt TS, releases 2.7.6, 2.7.7, 2.7.8, 2.7.9, 2.7.10, 2.7.11, 2.7.12, 2.8.0. Source template `keepassxc_en.ts`; translation files for every locale in the release except English variants (`en`, `en_GB`, `en_US`).
- **Firefox for iOS**, XLIFF 1.2, l10n repository snapshots 2026-09-24, 2026-10-23, 2026-11-26, 2026-12-14. Source `en-US`; twelve locales fixed in `datasets/sources.json`.

Imported translations count as approved when upstream shipped them as finished: TS messages without `type`, XLIFF targets without a `needs-*` or `new` state. Obsolete and vanished TS messages are not release content.

Synthetic fixtures (`fixtures/`) are never part of an evaluation.

## Splits

- **Translation memory**: approved translations of KeePassXC 2.7.6–2.7.10 and Firefox iOS 2026-09-24, 2026-10-23.
- **Evaluation**: KeePassXC 2.8.0 and Firefox iOS 2026-12-14. Imported into a release marked holdout, so their translations never enter the index. 2.7.11, 2.7.12 and 2026-11-26 are not used by B or C, which leaves a gap between memory and evaluation.
- **Locales for B and C**: KeePassXC `de, fr, ja, ru, es, zh_CN`; Firefox iOS `de, fr, ja, ru, es-ES, zh-CN`.
- Each evaluation string is put in exactly one bucket, by its source text compared with the memory releases of the same locale:
  - `exact`: same identity and same source revision exists in memory (handled by exact reuse, reported only as a reuse rate);
  - `same_text`: identical source text under another identity (another context or key);
  - `near_duplicate`: no exact text match, but a memory source with character-trigram Dice similarity >= 0.9;
  - `novel`: everything else.
  Retrieval and translation quality are reported per bucket; `novel` is the headline number. Strings with an empty reference are dropped and counted.

## A: incremental release processing

For each consecutive pair of releases (7 KeePassXC pairs, 3 Firefox pairs): a fresh database gets release N's source and every translation file. Release N+1's source file is then imported with `strategy=incremental` and, on an identical copy of the database, with `strategy=full`. Three trials per pair and strategy, each on its own copy.

Measured: string-locale pairs, jobs scheduled, jobs avoided (= model requests avoided, one request per job), rows written by table, import duration (median of trials), peak Go heap during the import.

Equivalence: release N+1's translation files are then imported into both databases and draft exports are compared. Strings whose source did not change but whose upstream translation did change between N and N+1 are counted separately: incremental processing keeps the approved translation there, which is correct behaviour for reuse but differs from upstream.

## B: translation memory retrieval

Queries: evaluation strings in buckets `same_text`, `near_duplicate`, `novel`, per locale. Each method returns up to 10 memory entries for the same project and target locale, from memory releases only.

Methods: none, exact text, lexical (pg_trgm similarity), vector (`BAAI/bge-small-en-v1.5` through fastembed, cosine, exact scan), hybrid (reciprocal rank fusion of the top 20 lexical and top 20 vector results, k = 60).

Relevance is defined on the target side only, which no method sees: a memory entry is relevant to a query when chrF (character 6-grams, beta = 2, whitespace ignored) between the entry's translation and the query's reference translation is at least 50. Plural messages use their last form. Sensitivity is reported at thresholds 35 and 65. Target-side similarity is a proxy for a useful example, not a judgement of one.

Metrics per method and bucket: Recall@1, @3, @5, @10 over queries that have at least one relevant entry in memory; MRR@10 over the same; useful-candidate rate (a relevant entry in the top 5) over all queries; irrelevant top-1 rate (top result not relevant) over queries where the method returned anything; query latency p50 and p95 over five repeated passes. For `same_text`, the share whose memory translation differs from the reference is reported as the incorrect-reuse rate an automatic text match would have.

## C: translation quality with retrieved examples

Same model, temperature 0, same evaluation strings, three prompt modes from `worker/lexicon_worker/prompt.py` (`translate-v1`): `source_only`, `context` (UI context, comments, glossary, previous translation), `rag` (context plus five hybrid-retrieved approved examples).

Sample: 100 `novel` strings per KeePassXC locale for `de, fr, ja`, drawn with seed 20261215 from the bucket, the same strings for every mode.

Metrics: chrF against the upstream reference; placeholder preservation and structural pass rate from the deterministic validator; terminology consistency (for terms in a glossary built from memory: an English UI term that appears in at least 10 memory sources and whose most common target rendering covers at least 80% of them; a candidate is consistent when it contains that rendering; the same glossary is the `context` and `rag` modes' required glossary); input and output tokens; latency.

Paid model calls need a budget approved first. The pipeline is checked with the mock provider; mock output is never reported as quality. Prompts are not tuned against this sample. chrF against one reference undervalues valid alternatives, and structural checks say nothing about meaning; no claim of better translations rests on either alone.

## D: validation

Clean set: approved translations in the evaluation releases with no issue of any severity, sampled with seed 20261215 (up to 300 per format and locale group).

Corruptions, one per variant, each applied where it is possible:
deleted placeholder; added placeholder not in the source; duplicated placeholder; lookalike placeholder (`%1` to `٪1`, `1%`, `$1`); broken XML (XLIFF: unclosed inline element, raw `&`); broken inline formatting (TS: dropped closing rich-text tag; XLIFF: changed inline id); missing plural form; stale source revision and unapproved candidate (through the export gate, on a release built for it).

Benign edits that must not be flagged as errors: reordering positional placeholders; replacing the translation with another locale's clean translation of the same string.

Metrics: detection recall per corruption type (an error-severity issue on the corrupted unit, or the export gate refusing the release); false-positive rate on benign edits; validation time per unit.

Naturally occurring defects are reported separately: every error-severity issue on approved translations in all locales of KeePassXC 2.8.0 and Firefox iOS 2026-12-14, with all error findings reviewed by hand and labelled real defect or false positive.

## E: review table

Workload: KeePassXC 2.8.0 with every locale imported (one release, all locales in one table). Same machine, same API process, same browser (Google Chrome, headless) for both:

- naive: one request for every row, DataTables in client-side mode;
- server-side: DataTables in server-side mode, 25 rows per page.

Measured over five runs each: response bytes, database query time (server timing header), time from navigation until the first page of rows is in the DOM, JS heap after load, time for a search and for a sort to redraw.

## F: export fidelity

Every file of every release in both datasets: parse, write, parse again and compare every unit field and file-level metadata; and byte comparison of the written file with the original. Then, through the API, import each KeePassXC 2.8.0 and Firefox iOS 2026-12-14 file and compare a draft export with the original. Obsolete messages and messages not in the source template are excluded from release exports by design and counted.

## Reporting

Every run writes raw output under `results/raw/` and a summary under `results/`. Summaries state sample sizes, dataset composition, hardware and software versions. Experiments that do not show an improvement are reported the same way as those that do.

## Changes after freezing

- 2026-12-15, A, before any result existed: trials run as an import inside a transaction that is rolled back, on the same database, instead of on separate copies. Copying a database with every locale took about four minutes per copy on the shared VM, which put the run at three hours. Every trial still starts from the identical state; the measured duration now ends before COMMIT, so commit time is not included for either strategy. The equivalence check still uses one committed database per strategy.
- 2026-12-15, D, after a first run whose detection numbers were not used: corruption and benign cases draw up to 300 clean units per case from the units where that case applies, instead of one 300-unit sample for all cases. A uniform sample held 32 KeePassXC units with placeholders and no plural message, too few to measure anything. The unapproved-candidate check uses the KeePassXC locale with the most unfinished translations; that turned out to be German again, with one.
- 2026-12-15, D, validator changes after results, reported as separate runs, never in place of the first: run 1 used the frozen rules. Run 2 makes a plural form without %n an error when the form covers more than one number (Qt Linguist reports it too); the corruption run showed Japanese and Chinese forms losing their count with only a warning. Run 3 accepts end tags HTML allows to omit and a `%N` that the source writes as a literal `N%`; both were false positives found while labelling shipped defects. The labels are on run 2's findings.
- 2026-12-15, C, after a mock-only dry run and before any model call: the memory-derived glossary also requires its rendering to appear in at most 5% of memory translations without the term (was 20%) and not to be among the 50 most common target units; for Japanese, renderings may not contain hiragana, which otherwise picked grammatical endings ("want" → "しますか"). The dry run showed pairs such as "enter" → "passwort" and "want" → "sie", which would have been sent to the model as required terms.
- 2026-12-15, C, before any model call: the project has no budget for paid APIs, so C uses a local open-weight model instead of `grok-4.5`: Qwen3-4B-Instruct-2507 (Apache-2.0), 4-bit GGUF (Q4_K_M), served by llama.cpp on the same laptop, temperature 0, JSON output constrained by the same schema. Everything else (sample, seed, modes, metrics) is unchanged. A 4B model translates worse than a frontier model, so absolute chrF says little; the comparison between prompt modes on the same model is the point.
