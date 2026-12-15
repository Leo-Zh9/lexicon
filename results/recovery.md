# Job queue crash recovery

`benchmarks/recovery/run.sh`, raw: `recovery.json`, worker logs in `raw/recovery-worker-*.log`. Mock provider: this measures the queue, not translations.

291 pending jobs (Firefox iOS 2026-10-23, de/fr/ja). Worker A ran with 8 threads, a 6 s lease, 400 ms simulated model latency and a 30% deterministic failure rate (half HTTP 503, half malformed JSON). It was killed with SIGKILL while holding 8 leases. Worker B started right after.

| | |
|---|---|
| jobs finished | 291 of 291 done, 0 failed (worker A 32 before it was killed, worker B 259) |
| attempts | 291 done, 73 transient, 48 invalid responses, 8 lease lost |
| jobs worker B finished after worker A died holding them | 8 of 8 |
| most attempts any job needed | 5 (the limit) |
| jobs completed more than once (successful attempts per job) | 0 |
| jobs with more than one stored candidate | 0 |
| done jobs without a candidate | 0 |
| machine translations approved | 0 |
| time to drain | 59 s |

The integration tests cover the cases a crash test cannot hit on purpose: a result posted after its lease expired is refused (`TestJobLeases`), a retried completion returns the first stored translation, and results for a revision a newer release replaced are refused (`TestSupersededResult`).

Rerun after the review fixes (re-queueing, edits cancelling running jobs); the first run gave the same counts. "No duplicate candidate" alone could not fail here, because the mock's output is the same for every attempt of a job and an identical text is folded into the existing row; the successful-attempt count can.
