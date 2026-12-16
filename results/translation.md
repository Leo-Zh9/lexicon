# C: translation quality with retrieved examples

Protocol: `docs/evaluation-protocol.md`, section C. Raw: `raw/translation-qwen3-4b.json` (every request with its prompt hash, retrieved ids, output, validator issues and scores), `raw/translation-qwen3-4b-compare.json` (paired bootstrap), `raw/translation-qwen3-4b.log`. Commands: `benchmarks/retrieval/setup.sh` (memory), then `benchmarks/translation/run.py --provider local --base-url http://127.0.0.1:8085/v1 --model Qwen3-4B-Instruct-2507-Q4_K_M` and `benchmarks/translation/compare.py`.

Model: Qwen3-4B-Instruct-2507 (Apache-2.0), 4-bit GGUF (Q4_K_M, 2.5 GB), served by llama.cpp's `llama-server` on the same laptop (Apple M5, 24 GB), temperature 0, output constrained to the worker's JSON schema. The project has no budget for paid APIs, so this replaces `grok-4.5` from the original protocol (change log, 2026-12-15). Cost: $0. The log's "about $1.51" line is run.py's estimate at the old API price, printed before the provider is chosen; nothing was billed.

Sample: 100 KeePassXC 2.8.0 strings per locale (de, fr, ja) whose source text is not in the memory (KeePassXC 2.7.6–2.7.10), drawn with seed 20261215. All three modes get the same 300 strings, so every comparison is paired.

Modes (`translate-v1`): `source_only`; `context` adds UI context, comments and a glossary of required terms built from memory; `rag` adds five hybrid-retrieved approved examples to `context`.

## Results

| | source_only | context | rag |
|---|---|---|---|
| chrF vs upstream reference (all) | 68.5 | 69.1 | **72.3** |
| de | 73.4 | 73.9 | **78.9** |
| fr | 67.9 | 68.8 | **72.0** |
| ja | 64.3 | 64.8 | 65.9 |
| structural pass (validator, no error) | 299/300 | 298/300 | 297/300 |
| glossary terms rendered as in memory | 75% of 239 | 89% of 238 | 93% of 239 |
| input tokens | 76k | 85k | 154k |
| median latency | 1.36 s | 1.19 s | 1.38 s |

Paired differences in mean chrF, 95% bootstrap interval over strings (10,000 resamples):

| | all | de | fr | ja |
|---|---|---|---|---|
| context − source_only | +0.6 (−1.9 to +3.1) | +0.5 (−3.7 to +4.8) | +0.9 (−2.7 to +4.6) | +0.4 (−4.3 to +5.3) |
| rag − context | **+3.1 (+0.6 to +5.8)** | **+5.0 (+0.1 to +10.2)** | +3.3 (−0.7 to +7.0) | +1.1 (−3.8 to +5.7) |
| rag − source_only | **+3.8 (+0.5 to +7.0)** | **+5.5 (+0.8 to +10.7)** | +4.2 (−0.9 to +9.1) | +1.6 (−5.2 to +8.0) |

What this shows: on this model, adding retrieved examples moved translations closer to what KeePassXC's translators actually shipped, by about 3 chrF points overall. The difference is clear for German, and points the same way but is not significant for French or Japanese on 100 strings each. Context and glossary alone made no measurable chrF difference. They did make the model use the project's established terms more often (75% → 89%), though that glossary is also in the prompt, so part of the gain is the model following instructions it was given.

Failures (all modes, 900 requests): one unanswered request (`context`, a German string; the model returned two forms where one was asked for, three times). Five translations dropped a placeholder: "%1 character(s)" in French in all three modes (the model wrote "1 caractère"), one `rag` French string that lost its leading `%1`, and one `rag` Japanese string that lost `%2`. The validator flagged every one; none would pass the export gate.

## Limits

- A 4B model at 4-bit is much weaker than a frontier model. The absolute chrF says little about what a production model would produce; only the comparison between modes on the same model is the result.
- chrF against one reference undervalues valid alternatives, and the structural checks say nothing about meaning. No translation was read by a native speaker. "Closer to the shipped translation" is the claim, not "better".
- The retrieved examples come from the same project's earlier releases, so `rag` partly measures how much KeePassXC 2.8.0 reuses its own wording. That is the situation the feature is for, but the gain may be smaller for a project with less repetition.
- One model, one project, three locales, 100 strings each. The German result has a wide interval (+0.1 to +10.2).
