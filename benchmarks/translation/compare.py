"""Paired comparison of prompt modes on the same strings: per locale and
overall, chrF and pass rates, with paired bootstrap intervals for the
differences. Reads run.py's raw output."""

import json
import random
import sys

PAIRS = [("context", "source_only"), ("rag", "context"), ("rag", "source_only")]


def boot(a, b, n=10000, seed=20261215):
    rnd = random.Random(seed)
    idx = range(len(a))
    diffs = []
    for _ in range(n):
        s = [rnd.choice(idx) for _ in idx]
        diffs.append(sum(a[i] - b[i] for i in s) / len(s))
    diffs.sort()
    return round(sum(x - y for x, y in zip(a, b)) / len(a), 3), round(diffs[int(0.025 * n)], 3), round(diffs[int(0.975 * n)], 3)


def passes(r):
    return 1.0 if "forms" in r and not any(i["severity"] == "error" for i in r["issues"]) else 0.0


def placeholders(r):
    return 1.0 if "forms" in r and not any(i["rule"].startswith("placeholder") and i["severity"] == "error" for i in r["issues"]) else 0.0


def terms(rs):
    t = sum(r["terms"] for r in rs if "forms" in r)
    return (round(sum(r["terms_consistent"] for r in rs if "forms" in r) / t, 3), t) if t else (None, 0)


def table(results, locales):
    # run.py appends one record per mode for each string in turn, so the
    # job index pairs the modes even when two strings share a source text.
    modes = list(dict.fromkeys(r["mode"] for r in results))
    by = {}
    for i, r in enumerate(results):
        if r["locale"] in locales:
            by.setdefault(r["mode"], {})[i // len(modes)] = r
    keys = sorted(set.intersection(*(set(v) for v in by.values())))
    row = {"strings": len(keys)}
    for mode, rs in by.items():
        sel = [rs[k] for k in keys]
        row[mode] = {"chrf": round(sum(r.get("chrf", 0.0) for r in sel) / len(sel), 2),
                     "answered": sum(1 for r in sel if "forms" in r),
                     "structural_pass": round(sum(map(passes, sel)) / len(sel), 3),
                     "placeholder_preserved": round(sum(map(placeholders, sel)) / len(sel), 3),
                     "term_consistency": terms(sel)}
    for a, b in PAIRS:
        if a in by and b in by:
            row[f"{a} - {b}"] = {"chrf": boot([by[a][k].get("chrf", 0.0) for k in keys], [by[b][k].get("chrf", 0.0) for k in keys]),
                                 "structural_pass": boot([passes(by[a][k]) for k in keys], [passes(by[b][k]) for k in keys])}
    return row


def main(path):
    raw = json.load(open(path))
    locales = sorted({r["locale"] for r in raw["results"]})
    out = {"model": raw["model"], "all": table(raw["results"], locales)}
    for l in locales:
        out[l] = table(raw["results"], [l])
    print(json.dumps(out, ensure_ascii=False, indent=1))
    return out


if __name__ == "__main__":
    for p in sys.argv[1:]:
        main(p)
