# Known limitations

## Formats

- Qt TS 2.1: length variants (`variants="yes"`, `<lengthvariant>`) are rejected. `<dependencies>`, `<userdata>`, `extra-*` elements, context comments and `<byte>` escapes are kept.
- XLIFF 1.2: `<group>`, `<bin-unit>`, `<alt-trans>`, `<seg-source>` (segmentation) and `<context-group>` are rejected with a structured error. XLIFF 2.0 is rejected.
- XML comments between elements are not kept.
- Byte-identical output is achieved for files written by `lupdate` and for Xcode-exported XLIFF. Files written by Transifex differ in escaping and layout (structurally identical, measured in `results/fidelity.md`).
- Obsolete and vanished TS messages are kept in the stored original file but left out of exports.
- Placeholders are Qt `arg()` markers or printf/Foundation specifiers, set per project. ICU MessageFormat and `.stringsdict` plural rules are not parsed.

## Identity and diffing

- A Qt TS message without an `id` changes identity when its source text changes. The similarity link that shows it as "modified" (trigram Dice >= 0.7 in the same context) is a heuristic and can pair the wrong strings in contexts with many similar messages.
- A change to a developer comment or location does not create a new source revision, so it does not mark translations stale.
- Release content is immutable; correcting a release means importing into a new release.
- Work is scheduled for the latest release. A result for a revision that a newer release replaced is refused.

## Workflow

- No authentication for the UI or the public API; the reviewer name is a header. Cross-site browser requests are refused by an `Origin` check, but anyone who can reach the port can act as a reviewer. Worker endpoints use a shared token, which defaults to `change-me` in `.env.example` and must be changed outside a laptop.
- When a re-queued job's model answers with exactly a text a reviewer already rejected, the candidate stays rejected and the pair is queued again at the next scheduling.
- Validation results are stored when a translation is written. Rule changes apply to new writes and at export, which always re-validates; stored statuses of older translations can lag behind the rules.
- Glossary checks match whole words case-insensitively and cannot handle inflection or an accent encoded differently in the term and the text; they are review items, not errors.
- In printf strings without a specifier or `%%`, `50% off` and `50%iger` are read as percentages, not as `% o` and `%i`.
- A plural form that covers one number may leave out `%n`, so a mistyped one there (`٪n`) is not reported.
- Deterministic validation checks structure and explicit constraints. It says nothing about whether a translation is accurate.

## Model calls

- A model request can run twice after an ambiguous failure (timeout after the provider accepted it). xAI documents no idempotency key; the second response is dropped by the lease check, but it is still billed.
- Structured output is requested through xAI's Responses API (`text.format` with a JSON schema) by default; `LLM_API_STYLE=chat` uses Chat Completions `response_format` for other providers.
- Self-reported model confidence is not collected or used.

## Retrieval

- Exact vector scan only; no approximate index. Measured latencies are for memories of a few thousand entries per locale.
- The embedding model (`BAAI/bge-small-en-v1.5`, English-only) embeds the English source side; it knows nothing about the target language.
- Relevance labels in the evaluation are target-side chrF against one reference: a proxy for a useful example.

## Operations

- The local Jenkins runs as root to use the host Docker socket.
- On a laptop VM the Docker disk fills quickly; `make docker-trim` prunes and returns freed blocks.
