# E: review table

Protocol: `docs/evaluation-protocol.md`, section E. Raw: `raw/review-table.json`. Command: `node benchmarks/review/run.mjs --project keepassxc-e --release 2.8.0 --locale "" --runs 5` (after `npm ci` in `benchmarks/review`).

Workload: KeePassXC 2.8.0 with all 45 locales in one release, reviewed in one table: 112,590 rows. Same API process, same MySQL, same machine, headless Chrome 158 through puppeteer-core with the cache disabled; one warm-up run, then five.

- **naive** (`web/bench/review-naive.html`): one request for every row, DataTables in client-side mode with its defaults.
- **server-side** (`/review`): DataTables in server-side mode, 25 rows per page; filtering, search, sorting and paging in MySQL.

| median of 5 | naive | server-side |
|---|---|---|
| response size for the first page | 39.9 MB | 48 KB |
| database time for that response | 119 ms | 6 ms |
| navigation to first rows drawn | 813 ms | 56 ms |
| JS heap after load | 113 MB | 2.2 MB |
| search "database", until redrawn | 33 ms | 390 ms |
| then sort by translation, until redrawn | 108 ms | 384 ms |

Spread across runs was small: first draw 802–871 ms naive, 55–57 ms server-side; heap identical to within 0.02%.

Server-side processing makes the page open 14× sooner with 1/830 of the data and 1/50 of the memory, at the cost of a database round trip on every interaction. Most of that is the full-text search: measured at the API, a page takes 5 ms, a sort by translation 50 ms, and the "database" search over all 45 locales 370 ms (ngram index; "database" is in about one string in eight). The sort above ran with the search still applied, so it carries the search cost. Within one locale (2,500 rows) these drop to a few milliseconds.

The two searches are not the same query: DataTables' client-side search matches every column, including context names such as `DatabaseOpenWidget`, and found 23,627 rows; the server-side search matches source and translation text and found 13,323.

The naive version's numbers grow with the release: every locale or release added makes the first load bigger, while the server-side page stays at 25 rows.
