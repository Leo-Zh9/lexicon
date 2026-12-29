# D: validation

Protocol: `docs/evaluation-protocol.md`, section D. Raw: `raw/validation-run{1,2,3}.json`, `raw/natural-defects-run{1,2,3}.jsonl`, labels in `labels/`.

Three runs. Run 1 used the rules as frozen. Run 2 makes a plural form without `%n` an error when the form covers more than one number. Run 3 also accepts end tags HTML allows to omit and a `%N` the source writes as a literal `N%`. Each change came from reading this experiment's misses or false positives, so the runs after 1 are not independent measurements of the changed rules.

## Defects in shipped files

Every approved translation in KeePassXC 2.8.0 (45 locales, 97,633 translated units) and Firefox for iOS 2026-12-14 (12 locales, 23,964 units).

| | KeePassXC 2.8.0 | Firefox iOS |
|---|---|---|
| error findings, run 1 | 139 in 24 locales | 0 |
| error findings, run 2 | 168 in 24 locales | 0 |
| error findings, run 3 | 166 in 23 locales | 0 |

I read all 168 run-2 findings and labelled each (`labels/natural-defects-keepassxc-2.8.0.jsonl`, rules in `benchmarks/validation/labels.py`):

| label | findings |
|---|---|
| real, visible to users | 163 (107 translations: 81 distinct messages in 22 locales) |
| real, displays correctly | 3 |
| false positive | 2 |

Precision 97.0% for visible defects, 98.8% for structural ones. The two false positives (Turkish `%10` for "10%", Romanian HTML without optional end tags) are what run 3 fixed.

What the real ones are:

- 77 missing placeholders. 54 are lookalikes the validator names in its message (`٪1` with the Arabic percent sign, `1%`, `$1`, `% 1`); 11 more are written with Burmese or Khmer digits or a space. Qt fills none of them, so users see the marker. The rest drop the value outright, e.g. Finnish "Download failed with error: %1" shows no error text.
- 42 Khmer plural messages with one form where Qt's rule for Khmer has two. For any count other than one Qt has no form to show.
- 29 plural forms without the count, mostly `٪n` in Arabic.
- 11 extra placeholders shown literally, e.g. Russian "permanently delete %n entry(s)?" translated with `"%1"`.
- 4 broken rich text: Brazilian Portuguese closes a `<b>` it never opens, so "Erro:" loses its bold; Arabic moves the link text out of its `<a>`; Galician moves the bold to the wrong sentence; German leaves `</strong>` off at the very end, which Qt renders the same as the English (checked later by rendering both with `QTextDocument`, see `hunt.md`), so that one is real in the file but not visible.

Firefox for iOS had no errors in any of the 12 locales, consistent with Mozilla's own checks in Pontoon.

These are findings from the files. Three of the strings were later reproduced in the running app (`hunts/evidence/keepassxc/STEPS.md`); the rest were not watched on screen.

## Labelled corruptions

Up to 300 clean units per case, each corrupted once (seed 20261215). Detection means an error-severity issue.

| case | KeePassXC run 1 | run 2 | run 3 | Firefox iOS run 1 / 3 |
|---|---|---|---|---|
| deleted placeholder | 284/300 | 292/300 | 290/300 | 300/300, 300/300 |
| added placeholder | 300/300 | 300/300 | 300/300 | 300/300, 300/300 |
| duplicated placeholder | 0/300 (warning) | 0/300 | 0/300 | 300/300, 300/300 |
| lookalike placeholder | 300/300 | 300/300 | 300/300 | 300/300, 299/300 |
| broken XML (XLIFF) | – | – | – | 300/300, 300/300 |
| dropped rich-text end tag | 235/300 | 235/300 | 170/300 | – |
| missing plural form | 300/300 | 300/300 | 300/300 | – |

- A duplicated Qt placeholder is a warning by design: `arg()` fills every occurrence, so `%1 %1` is unusual but not broken. In printf a duplicate consumes an extra argument and is an error.
- Undetected deletions removed a placeholder from a plural form that covers exactly one number, where Qt allows the count to be spelled out ("one row"). Of the five kept as examples, four removed `%n` and one (Estonian) removed a name, `%1`; the validator cannot tell which argument is the count, so that case is only a warning.
- Every undetected dropped end tag was `</p>` or, in run 3, `</html>`: HTML lets both be omitted, and Qt renders them the same. All 170 drops of a required end tag were caught.
- The one Firefox miss in run 3: Czech "a 1% dalších" reads as `% d`, a valid printf conversion with a space flag, so the validator sees the placeholder as present. At runtime that string would print a number in the middle of the word. The validator has since been changed to report this as an error; the numbers above are from the runs as made.

## Export gate

- Stale: a synthetic next release of Firefox iOS with 100 sampled source strings edited under the same ids. The release export flagged all 100 as stale and nothing else (de).
- Unapproved: KeePassXC 2.8.0's only unfinished German translation with text was flagged; no other locale has one, so n = 1. The integration tests cover the rest of this path.

## Benign edits

| edit | KeePassXC | Firefox iOS |
|---|---|---|
| positional placeholders swapped | 0/300 flagged | 0/300 flagged |
| another locale's clean translation | 0/300 flagged | 0/300 flagged |

## Speed

1.6–2.1 µs per unit across runs (Go, single thread, Apple M5, 121,597 units).
