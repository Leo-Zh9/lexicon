# F: export fidelity

Protocol: `docs/evaluation-protocol.md`, section F. Raw: `raw/fidelity.json`. Command: `go run ./benchmarks/fidelity`.

## Parser round trip

Every file of every release in both datasets: parse, write, parse again, compare every unit field and the file-level metadata; then compare bytes.

| | files | units | structurally identical | byte-identical | rejected |
|---|---|---|---|---|---|
| KeePassXC (TS), 8 releases | 343 | 795,343 | 343 | 8 | 0 |
| Firefox iOS (XLIFF), 4 snapshots | 52 | 104,316 | 52 | 52 | 0 |

The 8 byte-identical KeePassXC files are the `lupdate`-generated source templates. The other 335 were written by Transifex. After normalizing `&apos;` to `'` and `&quot;` to `"`, all 335 are byte-identical too: Transifex escapes apostrophes in most strings and leaves a few raw (in the German 2.8.0 file, 41 `<source>` elements escaped and 3 raw), which a writer cannot reproduce without storing the original bytes of each string. The original file is kept in `release_files` for that reason.

The first run of this experiment found 266 of these files differing in a second way: Transifex writes an empty unfinished translation as `<translation type="unfinished"/>`. The TS writer now does the same for files in Transifex's layout; before that change the count was 69 files differing in escaping only and 266 in both.

## Through the registry

Each file of KeePassXC 2.8.0 and Firefox iOS 2026-12-14 imported through the store, then exported as a draft for its locale, and compared unit by unit with the original by key.

| | files | units compared | equal | left out by design | exports deterministic |
|---|---|---|---|---|---|
| KeePassXC 2.8.0 | 45 | 109,909 | 109,909 | 948 messages not in the source template | yes |
| Firefox iOS 2026-12-14 | 12 | 25,716 | 25,716 | 0 | yes |

Compared fields: context, id, source, comments, translator comments, locations, notes, plural flag, translation forms, state, attributes, extras; plus language, version and per-file XLIFF metadata. The 948 KeePassXC messages exist in Transifex's locale files but not in the release's source template; a release export contains the release's strings, so they are counted and left out. No exported file is byte-identical to its original: the export follows the source template's order and includes strings the locale file lacked (as unfinished), and Transifex's escaping differs as above.
