# A: incremental release processing

Protocol: `docs/evaluation-protocol.md`, section A (with the recorded change: trials run in a rolled-back transaction on the same database). Raw: `raw/incremental-{keepassxc,firefox-ios}.json`. Command: `go build -o bin/bench-incremental ./benchmarks/incremental && ./bin/bench-incremental -trials 3`.

For each pair of consecutive releases, release N's source and every translation file were imported first. Release N+1's source file was then imported with version-aware scheduling (`incremental`) and with full reprocessing (`full`, every string and locale queued, as a pipeline without version awareness would). One job is one model request. Medians of three trials; job and row counts were identical across trials.

## KeePassXC (Qt TS, 41–43 locales)

| release pair | strings | added / modified / removed | string-locale pairs | jobs, full | jobs, incremental | of which untranslated in N | rows written, full → incremental | import ms, full → incremental |
|---|---|---|---|---|---|---|---|---|
| 2.7.6 → 2.7.7 | 2,231 | 163 / 20 / 44 | 91,471 | 91,471 | 15,730 | 8,227 | 262,060 → 186,319 | 5,684 → 5,588 |
| 2.7.7 → 2.7.8 | 2,245 | 23 / 25 / 9 | 92,045 | 92,045 | 14,421 | 12,453 | 264,617 → 186,993 | 5,547 → 4,854 |
| 2.7.8 → 2.7.9 | 2,252 | 12 / 1 / 5 | 92,332 | 92,332 | 13,266 | 12,733 | 266,046 → 186,980 | 5,721 → 5,652 |
| 2.7.9 → 2.7.10 | 2,329 | 105 / 8 / 28 | 95,489 | 95,489 | 16,604 | 11,971 | 272,676 → 193,791 | 6,689 → 5,266 |
| 2.7.10 → 2.7.11 | 2,373 | 102 / 24 / 58 | 97,293 | 97,293 | 16,887 | 11,721 | 278,388 → 197,982 | 4,788 → 3,945 |
| 2.7.11 → 2.7.12 | 2,373 | 0 / 0 / 0 | 99,666 | 99,666 | 12,520 | 12,520 | 288,852 → 201,706 | 6,090 → 5,052 |
| 2.7.12 → 2.8.0 | 2,502 | 162 / 12 / 33 | 107,586 | 107,586 | 19,402 | 11,920 | 306,661 → 218,477 | 7,236 → 5,564 |
| **all 7** | | | 675,882 | 675,882 | **108,830** | 81,545 | 1,939,300 → 1,372,248 | |

- 567,052 of 675,882 model requests avoided (83.9%) by reusing approved translations of unchanged source revisions (28 of those pairs already had a candidate awaiting review rather than an approved translation).
- 81,545 of the remaining requests are strings that release N had not translated either (KeePassXC locales range from 20% to 100% complete); 27,285 come from added or modified source strings.
- Rows written fall 29%, not 84%: both strategies write the release's membership and review rows for every string and locale, and those dominate.
- Import time falls little. Most of an import is diffing and writing those review rows, which both strategies do; the measurement ran on a laptop shared with other workloads (load average 8–10).
- Peak Go heap during the import: 6–7 MB incremental, 12–19 MB full.
- Modifications in KeePassXC are all found by the similarity link, since its messages have no ids.

## Firefox for iOS (XLIFF, 12 locales)

| snapshot pair | strings | added / modified / removed | pairs | jobs, incremental | of which untranslated in N | rows written, full → incremental |
|---|---|---|---|---|---|---|
| 09-24 → 10-23 | 1,973 | 78 / 0 / 74 | 23,676 | 1,921 | 985 | 71,237 → 49,482 |
| 10-23 → 11-26 | 2,013 | 44 / 0 / 4 | 24,156 | 1,951 | 1,423 | 72,619 → 50,414 |
| 11-26 → 12-14 | 2,145 | 132 / 3 / 0 | 25,740 | 2,813 | 1,193 | 76,849 → 53,922 |
| **all 3** | | | 73,572 | **6,685** | 3,601 | 220,705 → 153,818 |

66,887 of 73,572 model requests avoided (90.9%). Firefox versions its string ids when meaning changes, so true modifications are rare (3).

## Equivalence

After release N+1's upstream translation files were imported into both databases, draft exports of every locale were byte-identical between the two strategies, for all 10 pairs.

Reuse is not free of cost: when the source of a string does not change, its approved translation is kept, while upstream translators sometimes revise it anyway. Over the KeePassXC pairs that happened for 17,656 of 565,033 unchanged, translated string-locale pairs (3.1%), mostly in two waves (2.7.6 → 2.7.7: 6,400; 2.7.10 → 2.7.11: 8,326). Firefox: 125 of 66,887 (0.19%). A full-reprocessing pipeline would pick those revisions up by re-translating everything; incremental processing leaves them to whoever edits the translation.

## Environment

Apple M5, 10 cores, macOS; Go 1.27.4; MySQL 8.4.13 in Docker (Colima VM, 4 CPUs, 8 GB) with binary logging off. Duration ends before COMMIT for both strategies.
