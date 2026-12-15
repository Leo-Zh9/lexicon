"""Paired bootstrap over evaluation queries for retrieval method
differences, and threshold sensitivity. Reads run.py's raw output."""

import json
import random
import sys

TAUS = [35, 50, 65]


def rank(scores, tau):
    return next((i + 1 for i, s in enumerate(scores) if s >= tau), None)


def metrics(qs, method, tau):
    rr, r5 = [], []
    for q in qs:
        r = rank(q["methods"].get(method, []), tau)
        rr.append(1 / r if r else 0.0)
        r5.append(1.0 if r and r <= 5 else 0.0)
    return rr, r5


def boot(a, b, n=10000, seed=20261215):
    rnd = random.Random(seed)
    idx = range(len(a))
    diffs = []
    for _ in range(n):
        s = [rnd.choice(idx) for _ in idx]
        diffs.append(sum(a[i] - b[i] for i in s) / len(s))
    diffs.sort()
    return round(sum(x - y for x, y in zip(a, b)) / len(a), 4), round(diffs[int(0.025 * n)], 4), round(diffs[int(0.975 * n)], 4)


def main(path):
    raw = json.load(open(path))
    out = {}
    for tau in TAUS:
        qs = [q for q in raw["queries"] if q["bucket"] == "novel" and q["best_possible"] >= tau]
        row = {"answerable_novel": len(qs)}
        m = {k: metrics(qs, k, tau) for k in ["lexical", "vector", "hybrid"]}
        for k, (rr, r5) in m.items():
            row[k] = {"mrr@10": round(sum(rr) / len(qs), 4), "recall@5": round(sum(r5) / len(qs), 4)}
        for a, b in [("hybrid", "lexical"), ("vector", "lexical"), ("hybrid", "vector")]:
            row[f"{a}-{b}"] = {"recall@5": boot(m[a][1], m[b][1]), "mrr@10": boot(m[a][0], m[b][0])}
        out[f"tau{tau}"] = row
    st = [q for q in raw["queries"] if q["bucket"] == "same_text"]
    out["same_text_queries"] = len(st)
    out["same_text_memory_translation_differs"] = round(sum(1 for q in st if q.get("same_text_translation_differs")) / len(st), 4) if st else None
    print(json.dumps(out, indent=1))
    return out


if __name__ == "__main__":
    res = {p: main(p) for p in sys.argv[1:]}
