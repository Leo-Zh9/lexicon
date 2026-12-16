"""Writes site/data/gallery.json from the hunt: per project, what was
scanned, what was found, what Qt confirmed, and every reportable string
with a link to its line at the release tag."""

import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT))
from drafts import KIND, PROJECTS, example, not_live, reportable  # noqa: E402


def main():
    summary = json.loads((ROOT / "findings" / "summary.json").read_text())
    recheck = json.loads((ROOT / "recheck.json").read_text())
    targets = json.loads((ROOT / "targets.json").read_text())
    out = {"qt": "6.12.1", "projects": []}
    for name in sorted(summary, key=lambda n: -summary[n]["errors"]):
        s = summary[name]
        rows = [json.loads(l) for l in open(ROOT / "confirmed" / f"{name}.jsonl")]
        still = set(recheck.get(name, {}).get("still_on_branch", []))
        dead = not_live(name)
        keep = {}
        for r in rows:
            if reportable(r, still, dead):
                keep.setdefault((r["path"], r["line"]), r)
        strings = []
        for r in sorted(keep.values(), key=lambda r: (r["locale"], r["line"])):
            en, shown, n = example(r)
            strings.append({"locale": r["locale"], "url": r["url"], "path": r["path"], "line": r["line"],
                            "problem": KIND.get(r["issue"]["rule"], r["issue"]["rule"]), "english": en, "shown": shown + n})
        meta = PROJECTS.get(name, {"name": name, "platform": "Weblate"})
        out["projects"].append({
            "id": name, "name": meta["name"], "repo": s["repo"], "release": s["ref"], "commit": s["commit"],
            "platform": meta["platform"], "files": s["files_scanned"], "translated": s["translated_units"],
            "findings": s["errors"], "confirmed": sum(1 for r in rows if r["qt"]["visible"]),
            "reportable": len(strings), "languages": len({x["locale"] for x in strings}),
            "branch": recheck.get(name, {}).get("branch"), "strings": strings,
        })
    for t in targets:
        if t not in summary:
            continue
    (ROOT.parent / "site" / "data").mkdir(parents=True, exist_ok=True)
    (ROOT.parent / "site" / "data" / "gallery.json").write_text(json.dumps(out, ensure_ascii=False, separators=(",", ":")) + "\n")
    tot = {k: sum(p[k] for p in out["projects"]) for k in ["files", "translated", "findings", "confirmed", "reportable"]}
    print(tot)


if __name__ == "__main__":
    main()
