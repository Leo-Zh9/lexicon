"""Keeps the retrieval index in step with MySQL through the outbox."""

import logging
import time

from . import metrics

log = logging.getLogger("lexicon.indexer")
CONSUMER = "pgvector"


def sync_once(api, tm, batch: int = 200) -> int:
    """Applies outbox events after the index's own cursor. The cursor and
    the upserts commit together; a crash before commit replays the batch,
    which is safe because every event carries current state."""
    cursor = tm.cursor(CONSUMER)
    events = api.outbox(cursor, batch)
    if not events:
        return 0
    stats = tm.apply(events, CONSUMER)
    last = events[-1]["event_id"]
    api.ack(CONSUMER, last)
    metrics.INDEX_CURSOR.set(last)
    for k, v in stats.items():
        metrics.INDEX_EVENTS.labels(k).inc(v)
    log.info("index synced", extra={"events": len(events), "last_event_id": last, **stats})
    return len(events)


def reconcile(api, tm, page: int = 1000) -> dict:
    """Compares the index with every approved, index-eligible translation in
    MySQL: adds what is missing, refreshes what changed, deletes what
    should not be there."""
    want: set[int] = set()
    after = 0
    stats = {"upserted": 0, "unchanged": 0, "deleted": 0}
    while True:
        entries = api.approved(after, page)
        if not entries:
            break
        for e in entries:
            want.add(e["translation_revision_id"])
        s = tm.apply(entries)
        for k in ("upserted", "unchanged"):
            stats[k] += s[k]
        after = entries[-1]["translation_revision_id"]
    extra = sorted(tm.ids() - want)
    if extra:
        stats["deleted"] = tm.delete(extra)
    log.info("index reconciled", extra=stats)
    return stats


def run(api, tm, poll: float, stop) -> None:
    while not stop.is_set():
        try:
            n = sync_once(api, tm)
        except Exception:
            log.exception("index sync failed; retrying")
            n = 0
            stop.wait(5)
        if n == 0:
            stop.wait(poll)
