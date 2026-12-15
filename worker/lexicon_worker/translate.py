"""Runs translation jobs: retrieve, prompt, call the model, check the shape
of the answer, hand the candidate back to the API. The API validates the
content and stores it for human review; nothing here approves anything."""

import logging
import threading
import time

from . import metrics, prompt
from .api import LeaseLost
from .providers import PermanentError, TransientError
from .schema import InvalidResponse, parse_output

log = logging.getLogger("lexicon.worker")


class Heartbeat(threading.Thread):
    """Extends the lease while the model call runs. If the lease is lost the
    result will be refused anyway, so the job is abandoned early."""

    def __init__(self, api, job, lease_seconds):
        super().__init__(daemon=True)
        self.api, self.job, self.lease = api, job, lease_seconds
        self.done = threading.Event()
        self.lost = False

    def run(self):
        while not self.done.wait(self.lease / 3):
            try:
                self.api.heartbeat(self.job["id"], self.job["token"], self.lease)
            except LeaseLost:
                self.lost = True
                return
            except Exception:
                log.warning("heartbeat failed", extra={"job": self.job["id"]})


def retrieve(api, tm, job: dict, method: str, k: int) -> list[dict]:
    if tm is None or method == "none" or k == 0:
        return []
    start = time.monotonic()
    hits = tm.search(job["project_id"], job["locale"], job["source"], method, k * 2,
                     exclude_revisions=(job["source_revision_id"],))
    metrics.RETRIEVAL_LATENCY.labels(method).observe(time.monotonic() - start)
    # The index can lag behind MySQL: keep only examples still approved now.
    ok = api.still_approved([h["id"] for h in hits])
    dropped = [h for h in hits if h["id"] not in ok]
    if dropped:
        metrics.RETRIEVED_DROPPED.inc(len(dropped))
    return [h for h in hits if h["id"] in ok][:k]


def process(api, tm, provider, cfg, job: dict) -> str:
    hb = Heartbeat(api, job, cfg.lease_seconds)
    hb.start()
    ctx = {"job": job["id"], "attempt": job["attempt"], "project": job["project_id"], "locale": job["locale"]}
    try:
        examples = retrieve(api, tm, job, cfg.retrieval, cfg.retrieval_k) if cfg.prompt_mode == "rag" else []
        messages, digest = prompt.build(job, examples, cfg.prompt_mode)
        try:
            comp = provider.complete(messages, job)
        except TransientError as e:
            return _fail(api, job, "transient", str(e), ctx)
        except PermanentError as e:
            return _fail(api, job, "permanent", str(e), ctx)
        metrics.PROVIDER_LATENCY.labels(provider.name).observe(comp.latency_ms / 1000)
        metrics.TOKENS.labels(provider.name, comp.model, "input").inc(comp.input_tokens)
        metrics.TOKENS.labels(provider.name, comp.model, "output").inc(comp.output_tokens)
        try:
            out = parse_output(comp.text, len(job["plural_forms"]))
        except InvalidResponse as e:
            return _fail(api, job, "invalid_response", str(e), ctx)
        if hb.lost:
            metrics.JOBS.labels("lease_lost").inc()
            return "lease_lost"
        res = api.result(job["id"], job["token"], {
            "forms": out.translations, "notes": out.notes, "ambiguous_terms": out.ambiguous_terms,
            "provider": provider.name, "model": comp.model, "prompt_version": f"{prompt.PROMPT_VERSION}/{cfg.prompt_mode}",
            "prompt_sha256": digest,
            "retrieved": [{"id": e["id"], "score": round(e["score"], 4), "method": e["method"]} for e in examples],
            "input_tokens": comp.input_tokens, "output_tokens": comp.output_tokens, "latency_ms": comp.latency_ms,
        })
        outcome = "duplicate" if res.get("duplicate") else "stored"
        metrics.JOBS.labels(outcome).inc()
        log.info("job done", extra={**ctx, "translation": res["translation_revision_id"], "issues": len(res.get("issues") or []),
                                    "examples": len(examples), "latency_ms": comp.latency_ms})
        return outcome
    except LeaseLost as e:
        metrics.JOBS.labels("lease_lost").inc()
        log.warning("result refused", extra={**ctx, "reason": str(e)})
        return "lease_lost"
    except Exception as e:
        log.exception("job crashed", extra=ctx)
        return _fail(api, job, "transient", f"{type(e).__name__}: {e}", ctx)
    finally:
        hb.done.set()


def _fail(api, job, kind, msg, ctx) -> str:
    try:
        nxt = api.fail(job["id"], job["token"], kind, msg)
    except LeaseLost:
        nxt = "lease_lost"
    metrics.JOBS.labels(kind).inc()
    log.warning("job attempt failed", extra={**ctx, "kind": kind, "next": nxt, "error": msg[:200]})
    return kind
