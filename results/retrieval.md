# B: translation memory retrieval

Protocol: `docs/evaluation-protocol.md`, section B. Raw: `raw/retrieval-{keepassxc,firefox-ios}.json` (every query with each method's top-10 relevance scores), `raw/retrieval-*-compare.json` (bootstrap). Commands: `benchmarks/retrieval/setup.sh`, then `benchmarks/retrieval/run.py` and `compare.py`.

Memory: approved translations of KeePassXC 2.7.6–2.7.10 and Firefox iOS 2026-09-24 and 2026-10-23, indexed through the outbox like any approval. Queries: KeePassXC 2.8.0 and Firefox iOS 2026-12-14, imported as holdout releases, so their translations never entered the index (checked: the index's newest release sequence is the last memory release). A memory entry is relevant when chrF between its translation and the query's reference translation is at least 50; no method sees the target side.

## Composition

| | KeePassXC 2.8.0 | Firefox iOS 2026-12-14 |
|---|---|---|
| locales | de, fr, ja, ru, es, zh_CN | de, fr, ja, ru, es-ES, zh-CN |
| memory entries per locale | 1,730–2,456 | 1,919–1,998 |
| exact (reused, not queried) | 13,190 | 11,732 |
| same text, other identity | 303 | 148 |
| near duplicate (Dice >= 0.9) | 67 | 18 |
| novel | 1,331 | 469 |
| novel with a relevant entry in memory | 584 (44%) | 161 (34%) |

Queries need a reference: KeePassXC's Japanese and Firefox's Japanese, Spanish and Chinese had fewer new strings translated upstream, so fewer queries (Firefox zh-CN: none). Where upstream 2.8.0 revised a translation of an unchanged string, importing the holdout release superseded the memory's approved version, which then left the index; that shrinks some memories (French, Russian) and cannot leak a reference into them.

## Novel strings, relevance threshold 50

| | KeePassXC R@1 | R@5 | R@10 | MRR@10 | Firefox R@1 | R@5 | R@10 | MRR@10 |
|---|---|---|---|---|---|---|---|---|
| exact text | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| lexical (pg_trgm) | 0.634 | 0.805 | 0.897 | 0.712 | 0.596 | 0.689 | 0.758 | 0.642 |
| vector (bge-small) | 0.632 | 0.812 | 0.885 | 0.715 | 0.534 | 0.702 | 0.758 | 0.604 |
| hybrid (RRF) | 0.618 | **0.851** | **0.909** | 0.718 | 0.547 | 0.689 | **0.839** | 0.619 |

Recall is over queries with a relevant entry in memory. Over all novel queries, a relevant entry is in the top 5 for 35–37% (KeePassXC) and 24% (Firefox); the rest have nothing relevant in memory. The top-1 result is not relevant for 72–82% of all novel queries, which is why retrieved examples go into the prompt as context and never become translations by themselves.

Paired bootstrap, 10,000 resamples, 95% intervals of the difference:

| | KeePassXC R@5 | KeePassXC MRR | Firefox R@5 | Firefox MRR |
|---|---|---|---|---|
| hybrid − lexical | +0.046 [+0.019, +0.074] | +0.006 [−0.015, +0.025] | 0.000 [−0.044, +0.044] | −0.023 [−0.068, +0.019] |
| vector − lexical | +0.007 [−0.027, +0.041] | +0.003 [−0.026, +0.031] | +0.012 [−0.062, +0.093] | −0.039 [−0.109, +0.030] |

Threshold sensitivity (KeePassXC, hybrid − lexical, R@5): +0.009 [−0.010, +0.029] at 35, +0.046 at 50, +0.085 [+0.047, +0.123] at 65. The stricter the notion of relevant, the more hybrid helps; at 35 it does not.

What this supports: on KeePassXC, fusing trigram and embedding results puts a useful example in the top 5 for about 4–5 more of every 100 answerable novel strings than either method alone, without improving the top-ranked result (R@1 and MRR do not move). On Firefox's smaller query set no method is distinguishable from trigram search. A small English embedding model on its own did not beat trigram similarity for these short UI strings.

## Same text in another context

Exact text matches are near-perfect at finding a relevant entry (R@1 0.98 KeePassXC, 0.97 Firefox), but for 9.2% (KeePassXC) and 3.4% (Firefox) of these strings every memory translation of the identical English text differs from the reference: the same words in another screen were translated differently. Reusing them automatically would ship those; lexicon only reuses translations of the same identity and revision, and shows other matches as examples.

## Latency

Per query, PostgreSQL 17 with pgvector 1.0 in Docker, exact scan, ~2,000 entries per locale, five passes:

| | p50 ms | p95 ms |
|---|---|---|
| exact | 0.9 | 1.5 |
| lexical | 4.9–6.6 | 12.4–12.9 |
| vector | 1.8–1.9 | 2.7–3.0 |
| hybrid (two queries plus fusion in Python) | 7.1–8.5 | 14.7–15.9 |

At this size an approximate index has nothing to win, so none was added.
