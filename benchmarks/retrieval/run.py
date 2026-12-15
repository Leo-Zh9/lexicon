"""Experiment B: translation memory retrieval. See docs/evaluation-protocol.md.

Needs the compose stack with the evaluation project loaded (benchmarks/retrieval/setup.sh)
and the index built from memory releases only.

    worker/.venv/bin/python benchmarks/retrieval/run.py --project keepassxc-eval --eval-release 2.8.0 \
        --memory-max-seq 5 --locales de,fr,ja,ru,es,zh_CN --out results/raw/retrieval-keepassxc.json
"""

import argparse
import json
import platform
import statistics
import sys
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path[:0] = [str(ROOT / "worker"), str(ROOT / "benchmarks")]

from common import chrf as C  # noqa: E402
from common.data import bucket, memory, mysql, queries  # noqa: E402
from lexicon_worker.embed import FastEmbedEmbedder  # noqa: E402
from lexicon_worker.tm import TM  # noqa: E402

METHODS = ["exact", "lexical", "vector", "hybrid"]
KS = [1, 3, 5, 10]
THRESHOLDS = [35, 50, 65]
PASSES = 5


def last(forms):
    return forms[-1] if forms else ""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--project", required=True)
    ap.add_argument("--eval-release", required=True)
    ap.add_argument("--memory-max-seq", type=int, required=True)
    ap.add_argument("--locales", required=True)
    ap.add_argument("--pg", default="postgresql://lexicon:lexicon@127.0.0.1:5432/lexicon_tm")
    ap.add_argument("--model", default="BAAI/bge-small-en-v1.5")
    ap.add_argument("--out", required=True)
    a = ap.parse_args()

    db = mysql()
    with db.cursor() as c:
        c.execute("SELECT id FROM projects WHERE slug = %s", (a.project,))
        project_id = c.fetchone()[0]
    db.close()
    emb = FastEmbedEmbedder(a.model)
    tm = TM(a.pg, emb)
    raw = {"project": a.project, "eval_release": a.eval_release, "memory_max_seq": a.memory_max_seq, "embedding_model": a.model,
           "python": platform.python_version(), "machine": platform.machine(), "date": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
           "locales": {}}
    per_query = []
    latencies = {m: [] for m in METHODS}
    for locale in a.locales.split(","):
        mem = memory(a.pg, project_id, locale, a.memory_max_seq)
        mem_sources = {m["source"] for m in mem}
        mem_list = list(mem_sources)
        mem_grams = {m["id"]: C.ngrams(last(m["forms"])) for m in mem}
        qs = queries(a.project, a.eval_release, a.memory_max_seq, locale)
        counts = {"exact": 0, "same_text": 0, "near_duplicate": 0, "novel": 0, "empty_reference": 0}
        evalq = []
        for q in qs:
            if not last(q["reference"]).strip():
                counts["empty_reference"] += 1
                continue
            b = bucket(q, mem_sources, mem_list)
            counts[b] += 1
            if b != "exact":
                q["bucket"] = b
                evalq.append(q)
        raw["locales"][locale] = {"memory_entries": len(mem), "queries": counts}
        print(f"{locale}: memory {len(mem)} entries, buckets {counts}", flush=True)
        vecs = emb.embed([q["source"] for q in evalq]) if evalq else []
        for qi, q in enumerate(evalq):
            ref = C.ngrams(last(q["reference"]))
            # Labels from the target side only: every memory entry is scored.
            scores = {mid: C.chrf_grams(g, ref) for mid, g in mem_grams.items()}
            rec = {"locale": locale, "bucket": q["bucket"], "source": q["source"], "reference": last(q["reference"]),
                   "best_possible": max(scores.values()) if scores else 0.0, "methods": {}}
            if q["bucket"] == "same_text":
                same = [m for m in mem if m["source"] == q["source"]]
                rec["same_text_translation_differs"] = all(last(m["forms"]) != last(q["reference"]) for m in same)
            for method in METHODS:
                times = []
                hits = []
                for p in range(PASSES):
                    t0 = time.perf_counter()
                    hits = tm.search(project_id, locale, q["source"], method, 10, exclude_revisions=(q["source_revision_id"],),
                                     vec=vecs[qi] if method in ("vector", "hybrid") else None, max_release_seq=a.memory_max_seq)
                    times.append((time.perf_counter() - t0) * 1000)
                latencies[method].extend(times)
                rec["methods"][method] = [round(scores.get(h["id"], 0.0), 2) for h in hits]
            per_query.append(rec)
    raw["summary"] = summarize(per_query, latencies)
    raw["queries"] = per_query
    Path(a.out).write_text(json.dumps(raw, ensure_ascii=False, indent=1) + "\n")
    print_summary(raw["summary"])


def summarize(per_query, latencies):
    out = {"latency_ms": {m: {"p50": round(statistics.median(v), 2), "p95": round(sorted(v)[int(0.95 * (len(v) - 1))], 2), "n": len(v)}
                          for m, v in latencies.items() if v}}
    for tau in THRESHOLDS:
        for b in ["novel", "near_duplicate", "same_text", "all"]:
            qs = [q for q in per_query if b == "all" or q["bucket"] == b]
            if not qs:
                continue
            answerable = [q for q in qs if q["best_possible"] >= tau]
            row = {"queries": len(qs), "with_relevant_in_memory": len(answerable)}
            for method in ["none"] + METHODS:
                m = {}
                ranks = []
                for q in qs:
                    s = q["methods"].get(method, [])
                    r = next((i + 1 for i, x in enumerate(s) if x >= tau), None)
                    ranks.append((q, r, s))
                for k in KS:
                    m[f"recall@{k}"] = round(sum(1 for q, r, _ in ranks if q["best_possible"] >= tau and r and r <= k) / len(answerable), 4) if answerable else None
                m["mrr@10"] = round(sum(1 / r for q, r, _ in ranks if q["best_possible"] >= tau and r) / len(answerable), 4) if answerable else None
                m["useful@5"] = round(sum(1 for _, r, _ in ranks if r and r <= 5) / len(qs), 4)
                returned = [(r, s) for _, r, s in ranks if s]
                m["irrelevant_top1"] = round(sum(1 for _, s in returned if s[0] < tau) / len(returned), 4) if returned else None
                m["returned_any"] = len(returned)
                row[method] = m
            if b == "same_text":
                row["same_text_translation_differs"] = round(sum(1 for q in qs if q.get("same_text_translation_differs")) / len(qs), 4)
            out[f"tau{tau}/{b}"] = row
    return out


def print_summary(s):
    for key in ["tau50/novel", "tau50/near_duplicate", "tau50/same_text", "tau50/all"]:
        if key not in s:
            continue
        row = s[key]
        print(f"{key}: queries={row['queries']} answerable={row['with_relevant_in_memory']}")
        for m in ["exact", "lexical", "vector", "hybrid"]:
            r = row[m]
            print(f"  {m:8s} R@1={r['recall@1']} R@5={r['recall@5']} R@10={r['recall@10']} MRR={r['mrr@10']} useful@5={r['useful@5']} irrelevant@1={r['irrelevant_top1']}")
    print("latency", s["latency_ms"])


if __name__ == "__main__":
    main()
