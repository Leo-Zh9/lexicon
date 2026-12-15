#!/usr/bin/env bash
# Crash recovery for the job queue. Needs pending jobs (any project) and the
# compose stack. Worker A runs with simulated failures and is killed with
# SIGKILL mid-request; worker B takes over expired leases. The invariants are
# then checked in MySQL. Mock provider only: this measures the queue, not
# translation quality.
set -euo pipefail
cd "$(dirname "$0")/../.."
OUT=${OUT:-results/recovery.json}
PY=worker/.venv/bin/python
export WORKER_TOKEN=${WORKER_TOKEN:-change-me} LLM_PROVIDER=mock MOCK_FAIL_RATE=${MOCK_FAIL_RATE:-0.3} MOCK_LATENCY_MS=${MOCK_LATENCY_MS:-400} \
  JOB_LEASE_SECONDS=${JOB_LEASE_SECONDS:-6} WORKER_CONCURRENCY=8 POLL_SECONDS=0.5 RETRIEVAL=none
sql() { docker compose exec -T mysql mysql -N -ulexicon -plexicon lexicon -e "$1" 2>/dev/null; }

before=$(sql "SELECT COUNT(*) FROM translation_jobs WHERE status='pending'")
[ "$before" -gt 0 ] || { echo "no pending jobs"; exit 1; }
start=$(date +%s)
export PYTHONPATH=worker
METRICS_PORT=9111 WORKER_ID=worker-a $PY -m lexicon_worker translate > results/raw/recovery-worker-a.log 2>&1 &
A=$!
# Wait until worker A holds leases, then kill it mid-request.
for i in $(seq 1 50); do
  [ "$(sql "SELECT COUNT(*) FROM translation_jobs WHERE status='leased'")" -gt 0 ] && break
  sleep 0.2
done
sleep ${KILL_AFTER:-2}
leased_at_kill=$(sql "SELECT COUNT(*) FROM translation_jobs WHERE status='leased'")
kill -9 $A
wait $A 2>/dev/null || true
METRICS_PORT=9112 WORKER_ID=worker-b $PY -m lexicon_worker translate > results/raw/recovery-worker-b.log 2>&1 &
B=$!
for i in $(seq 1 300); do
  left=$(sql "SELECT COUNT(*) FROM translation_jobs WHERE status IN ('pending','leased')")
  [ "$left" -eq 0 ] && break
  sleep 1
done
kill $B 2>/dev/null || true
wait $B 2>/dev/null || true
end=$(date +%s)

q() { sql "$1" | tr -d '\n'; }
cat > "$OUT" <<JSON
{
  "pending_before": $before,
  "leased_when_worker_a_was_killed": $leased_at_kill,
  "mock_fail_rate": $MOCK_FAIL_RATE,
  "lease_seconds": $JOB_LEASE_SECONDS,
  "seconds_to_drain": $((end - start)),
  "jobs_by_status": $(q "SELECT JSON_OBJECTAGG(status, n) FROM (SELECT status, COUNT(*) n FROM translation_jobs GROUP BY status) t"),
  "attempts_by_outcome": $(q "SELECT JSON_OBJECTAGG(outcome, n) FROM (SELECT outcome, COUNT(*) n FROM job_attempts GROUP BY outcome) t"),
  "jobs_finished_by_worker_b_after_a_held_them": $(q "SELECT COUNT(DISTINCT a.job_id) FROM job_attempts a JOIN job_attempts b ON b.job_id = a.job_id AND b.attempt > a.attempt WHERE a.worker = 'worker-a' AND a.outcome = 'lease_lost' AND b.worker = 'worker-b' AND b.outcome IN ('done','validation_failed')"),
  "max_attempts_used": $(q "SELECT MAX(attempts) FROM translation_jobs"),
  "jobs_completed_more_than_once": $(q "SELECT COUNT(*) FROM (SELECT job_id FROM job_attempts WHERE outcome IN ('done','validation_failed') GROUP BY job_id HAVING COUNT(*) > 1) t"),
  "jobs_with_more_than_one_candidate": $(q "SELECT COUNT(*) FROM (SELECT job_id FROM translation_revisions WHERE job_id IS NOT NULL GROUP BY job_id HAVING COUNT(*) > 1) t"),
  "late_results_refused": $(q "SELECT COUNT(*) FROM job_attempts WHERE outcome = 'lease_lost' AND error <> 'lease expired'"),
  "done_jobs_without_candidate": $(q "SELECT COUNT(*) FROM translation_jobs j WHERE j.status='done' AND NOT EXISTS (SELECT 1 FROM translation_revisions t WHERE t.id = j.result_revision_id)"),
  "machine_translations_approved": $(q "SELECT COUNT(*) FROM translation_revisions WHERE origin='llm' AND status='approved'")
}
JSON
cat "$OUT"
