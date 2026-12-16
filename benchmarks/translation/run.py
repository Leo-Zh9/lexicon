"""Experiment C: translation quality by prompt mode. See docs/evaluation-protocol.md.

Uses the evaluation project of experiment B (benchmarks/retrieval/setup.sh).
The mock provider checks the pipeline only; its output is not translation
quality. A paid provider runs only with --budget-usd, and stops before the
first request if the estimated cost is above it.

    worker/.venv/bin/python benchmarks/translation/run.py --provider mock --out results/raw/translation-mock.json
"""

import argparse
import json
import os
import random
import re
import statistics
import subprocess
import sys
import time
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path[:0] = [str(ROOT / "worker"), str(ROOT / "benchmarks")]

from common import chrf as C  # noqa: E402
from common.data import bucket, memory, mysql, queries  # noqa: E402
from lexicon_worker import prompt  # noqa: E402
from lexicon_worker.embed import FastEmbedEmbedder  # noqa: E402
from lexicon_worker.providers import MockProvider, OpenAICompatibleProvider, PermanentError, TransientError  # noqa: E402
from lexicon_worker.schema import InvalidResponse, parse_output  # noqa: E402
from lexicon_worker.tm import TM  # noqa: E402

SEED = 20261215
MODES = ["source_only", "context", "rag"]
STOP = set("the a an and or of to in on for with is are be this that your you it its from by as at not no can will has have was were all any".split())
SPACELESS = ("ja", "zh", "ko", "th")


def plural_forms(locale, numerus):
    if not numerus:
        return ["Translation"]
    out = subprocess.run([str(ROOT / "bin" / "lexicon"), "plural", locale], capture_output=True, text=True, check=True).stdout
    return json.loads(out)


def target_units(text, locale):
    t = text.lower()
    if locale.split("_")[0].split("-")[0] in SPACELESS:
        s = re.sub(r"\s+", "", t)
        return {s[i:i + n] for n in (2, 3, 4) for i in range(len(s) - n + 1)}
    words = re.findall(r"\w+", t)
    return set(words) | {" ".join(words[i:i + 2]) for i in range(len(words) - 1)}


def build_glossary(mem, locale):
    """English UI terms seen in >= 10 memory sources whose most common
    target rendering covers >= 80% of them, appears in <= 5% of the other
    memory translations, and is not one of the 50 most common target
    units overall."""
    docs = [(set(w for w in re.findall(r"[a-z]+", m["source"].lower()) if len(w) >= 4 and w not in STOP),
             target_units(" ".join(m["forms"]), locale)) for m in mem]
    df = Counter(w for src, _ in docs for w in src)
    common = {u for u, _ in Counter(u for _, tgt in docs for u in tgt).most_common(50)}
    glossary = {}
    for term, n in df.items():
        if n < 10:
            continue
        with_t = [tgt for src, tgt in docs if term in src]
        without = [tgt for src, tgt in docs if term not in src]
        cov = Counter(u for tgt in with_t for u in tgt)
        best = None
        for unit, c in cov.most_common(40):
            if c / len(with_t) < 0.8:
                break
            if unit in common or (locale.startswith("ja") and re.search(r"[\u3040-\u309f]", unit)):
                continue
            other = sum(1 for tgt in without if unit in tgt) / max(1, len(without))
            if other <= 0.05 and (best is None or len(unit) > len(best)):
                best = unit
        if best:
            glossary[term] = best
    return glossary


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--project", default="keepassxc-eval")
    ap.add_argument("--eval-release", default="2.8.0")
    ap.add_argument("--memory-max-seq", type=int, default=5)
    ap.add_argument("--locales", default="de,fr,ja")
    ap.add_argument("--per-locale", type=int, default=100)
    ap.add_argument("--provider", default="mock", choices=["mock", "local", "openai_compatible"],
                    help="local: an OpenAI-compatible server on this machine (llama.cpp), no key, no cost")
    ap.add_argument("--model", default=os.environ.get("LLM_MODEL", "grok-4.5"))
    ap.add_argument("--base-url", default=os.environ.get("LLM_BASE_URL", "https://api.x.ai/v1"))
    ap.add_argument("--budget-usd", type=float, default=0)
    ap.add_argument("--price-in", type=float, default=2.0, help="USD per million input tokens")
    ap.add_argument("--price-out", type=float, default=6.0, help="USD per million output tokens")
    ap.add_argument("--pg", default="postgresql://lexicon:lexicon@127.0.0.1:5432/lexicon_tm")
    ap.add_argument("--estimate-only", action="store_true")
    ap.add_argument("--out", required=True)
    a = ap.parse_args()

    db = mysql()
    with db.cursor() as c:
        c.execute("SELECT id FROM projects WHERE slug = %s", (a.project,))
        project_id = c.fetchone()[0]
    emb = FastEmbedEmbedder("BAAI/bge-small-en-v1.5")
    tm = TM(a.pg, emb)
    rng = random.Random(SEED)
    jobs = []
    glossaries = {}
    for locale in a.locales.split(","):
        mem = memory(a.pg, project_id, locale, a.memory_max_seq)
        glossaries[locale] = build_glossary(mem, locale)
        srcs = {m["source"] for m in mem}
        lst = list(srcs)
        novel = [q for q in queries(a.project, a.eval_release, a.memory_max_seq, locale)
                 if q["reference"] and q["reference"][-1].strip() and bucket(q, srcs, lst) == "novel"]
        rng.shuffle(novel)
        for q in novel[:a.per_locale]:
            with db.cursor() as c:
                c.execute("""SELECT sp.source_text, tr.forms FROM work_items wi
                             JOIN releases rel ON rel.id = wi.release_id AND rel.name = %s
                             JOIN source_revisions sp ON sp.id = wi.prev_revision_id
                             JOIN translation_revisions tr ON tr.source_revision_id = wi.prev_revision_id AND tr.locale = wi.locale AND tr.status = 'approved'
                             WHERE wi.identity_id = %s AND wi.locale = %s""", (a.eval_release, q["identity_id"], locale))
                prev = c.fetchone()
                c.execute("SELECT rs.meta FROM release_strings rs JOIN releases rel ON rel.id = rs.release_id AND rel.name = %s WHERE rs.identity_id = %s",
                          (a.eval_release, q["identity_id"]))
                meta = json.loads(c.fetchone()[0])
            gl = [{"source": t, "target": r} for t, r in glossaries[locale].items() if re.search(rf"\b{t}\b", q["source"].lower())]
            tokens = re.findall(r"%L?(?:[1-9][0-9]?|n)", q["source"])
            jobs.append({"id": len(jobs) + 1, "attempt": 1, "project_id": project_id, "locale": locale, "source_locale": "en",
                         "source": q["source"], "plural_forms": plural_forms(locale, q["numerus"]), "placeholder_tokens": tokens,
                         "placeholders": "qt", "context": q["context"], "comment": meta.get("comment", ""), "extra_comment": meta.get("extra_comment", ""),
                         "glossary": gl, "previous_source": prev[0] if prev else "", "previous_forms": json.loads(prev[1]) if prev else [],
                         "markup": False, "source_revision_id": q["source_revision_id"], "reference": q["reference"], "numerus": q["numerus"]})
    db.close()
    print(f"{len(jobs)} strings, glossary sizes {{{', '.join(f'{k}: {len(v)}' for k, v in glossaries.items())}}}", flush=True)

    # Prompts first: retrieval, rendering and a cost estimate before any call.
    work = []
    for job in jobs:
        hits = tm.search(project_id, job["locale"], job["source"], "hybrid", 5, exclude_revisions=(job["source_revision_id"],),
                         max_release_seq=a.memory_max_seq)
        for mode in MODES:
            msgs, digest = prompt.build(job, hits if mode == "rag" else [], mode)
            work.append((job, mode, msgs, digest, hits if mode == "rag" else []))
    est_in = sum(len(m[0]["content"]) for _, _, m, _, _ in work) / 3.0
    est_out = 120 * len(work)
    est_cost = est_in / 1e6 * a.price_in + est_out / 1e6 * a.price_out
    print(f"{len(work)} requests, estimated {est_in:.0f} input and {est_out} output tokens, about ${est_cost:.2f} at ${a.price_in}/${a.price_out} per million", flush=True)
    if a.estimate_only:
        return
    if a.provider == "mock":
        prov = MockProvider()
    elif a.provider == "local":
        if "127.0.0.1" not in a.base_url and "localhost" not in a.base_url:
            sys.exit("--provider local needs a --base-url on this machine")
        est_cost = 0.0
        prov = OpenAICompatibleProvider(a.base_url, "local", a.model, 300, 0.0, "chat")
    else:
        if a.budget_usd <= 0 or est_cost > a.budget_usd:
            sys.exit(f"refusing to call {a.model}: estimated ${est_cost:.2f}, approved budget ${a.budget_usd:.2f}")
        prov = OpenAICompatibleProvider(a.base_url, os.environ.get("LLM_API_KEY", ""), a.model, 60, 0.0, os.environ.get("LLM_API_STYLE", "responses"))

    results = []
    spent = 0.0
    for job, mode, msgs, digest, hits in work:
        rec = {"locale": job["locale"], "mode": mode, "source": job["source"], "numerus": job["numerus"], "reference": job["reference"], "prompt_sha256": digest,
               "retrieved": [h["id"] for h in hits]}
        for attempt in range(3):
            try:
                comp = prov.complete(msgs, job)
                out = parse_output(comp.text, len(job["plural_forms"]))
                rec.update(forms=out.translations, notes=out.notes, input_tokens=comp.input_tokens, output_tokens=comp.output_tokens,
                           latency_ms=comp.latency_ms, model=comp.model)
                if a.provider == "openai_compatible":
                    spent += comp.input_tokens / 1e6 * a.price_in + comp.output_tokens / 1e6 * a.price_out
                break
            except (TransientError, InvalidResponse) as e:
                rec["error"] = f"{type(e).__name__}: {e}"
                time.sleep(2 ** attempt)
            except PermanentError as e:
                sys.exit(f"permanent provider error: {e}")
        if a.provider == "openai_compatible" and spent > a.budget_usd:
            sys.exit(f"stopped: spent ${spent:.2f} of ${a.budget_usd:.2f}")
        results.append(rec)

    # Deterministic validation through the Go validator.
    lines = [json.dumps({"format": "ts", "locale": r["locale"], "source": r["source"], "numerus": r["numerus"],
                         "forms": r.get("forms", [])}, ensure_ascii=False) for r in results]
    issues = subprocess.run([str(ROOT / "bin" / "lexicon"), "check"], input="\n".join(lines) + "\n", capture_output=True, text=True, check=True).stdout.splitlines()
    for r, line in zip(results, issues):
        r["issues"] = json.loads(line)
        forms = r.get("forms", [])
        ref = r["reference"]
        pairs = list(zip(forms, ref))
        r["chrf"] = statistics.mean(C.chrf(h, g) for h, g in pairs) if pairs else 0.0
        gl = {t: rr for t, rr in glossaries[r["locale"]].items() if re.search(rf"\b{t}\b", r["source"].lower())}
        r["terms"] = len(gl)
        r["terms_consistent"] = sum(1 for t, rr in gl.items() if rr in target_units(" ".join(forms), r["locale"])) if forms else 0

    summary = {}
    for mode in MODES:
        rs = [r for r in results if r["mode"] == mode]
        ok = [r for r in rs if "forms" in r]
        ph = [r for r in ok if not any(i["rule"].startswith("placeholder") and i["severity"] == "error" for i in r["issues"])]
        struct = [r for r in ok if not any(i["severity"] == "error" for i in r["issues"])]
        terms = sum(r["terms"] for r in ok)
        summary[mode] = {
            "requests": len(rs), "answered": len(ok),
            "chrf_mean": round(statistics.mean(r["chrf"] for r in ok), 2) if ok else None,
            "placeholder_preserved": round(len(ph) / len(ok), 4) if ok else None,
            "structural_pass": round(len(struct) / len(ok), 4) if ok else None,
            "term_consistency": round(sum(r["terms_consistent"] for r in ok) / terms, 4) if terms else None, "term_occurrences": terms,
            "input_tokens": sum(r.get("input_tokens", 0) for r in ok), "output_tokens": sum(r.get("output_tokens", 0) for r in ok),
            "latency_ms_p50": statistics.median(r["latency_ms"] for r in ok) if ok else None,
        }
    out = {"provider": a.provider, "model": prov.model, "prompt_version": prompt.PROMPT_VERSION, "seed": SEED,
           "estimated_cost_usd": round(est_cost, 2), "spent_usd": round(spent, 4), "glossary": glossaries,
           "note": "mock output is the source text tagged with the locale; it checks the pipeline and says nothing about translation quality" if a.provider == "mock" else "",
           "summary": summary, "results": results}
    Path(a.out).write_text(json.dumps(out, ensure_ascii=False, indent=1) + "\n")
    for mode, s in summary.items():
        print(mode, s)


if __name__ == "__main__":
    main()
