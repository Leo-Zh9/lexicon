"""chrF (Popović 2015): character n-gram F-score, n = 1..6, beta = 2,
whitespace removed, precision and recall averaged over n before combining.
Scores are 0-100."""

from collections import Counter

N = 6
BETA = 2.0


def ngrams(text: str) -> list[Counter]:
    s = "".join(text.split())
    return [Counter(s[i:i + n] for i in range(len(s) - n + 1)) for n in range(1, N + 1)]


def chrf_grams(hyp: list[Counter], ref: list[Counter]) -> float:
    precs, recs = [], []
    for h, r in zip(hyp, ref):
        th, tr = sum(h.values()), sum(r.values())
        if th == 0 or tr == 0:
            continue
        m = sum((h & r).values())
        precs.append(m / th)
        recs.append(m / tr)
    if not precs:
        return 0.0
    p, r = sum(precs) / len(precs), sum(recs) / len(recs)
    if p + r == 0:
        return 0.0
    b2 = BETA * BETA
    return 100 * (1 + b2) * p * r / (b2 * p + r)


def chrf(hyp: str, ref: str) -> float:
    return chrf_grams(ngrams(hyp), ngrams(ref))
