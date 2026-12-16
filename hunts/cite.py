"""Snapshots the strings a filed report cites, so scripts/bugs.py can tell
when translators fix them upstream without the hunt's cache.

    python3 hunts/cite.py nextcloud-desktop keepassxc qbittorrent

Writes findings/cited/<target>.json: one entry per translated string with
its file, context, English source and the broken forms as filed.
"""

import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from drafts import ROOT, not_live, reportable  # noqa: E402

OUT = ROOT.parent / "findings" / "cited"


def main(targets):
    recheck = json.loads((ROOT / "recheck.json").read_text())
    OUT.mkdir(parents=True, exist_ok=True)
    for target in targets:
        still = set(recheck[target]["still_on_branch"])
        dead = not_live(target)
        keep = {}
        for r in map(json.loads, open(ROOT / "confirmed" / f"{target}.jsonl")):
            if reportable(r, still, dead):
                keep.setdefault((r["path"], r["line"]), r)
        cited = [{"path": r["path"], "line": r["line"], "locale": r["locale"], "context": r["context"],
                  "source": r["source"], "comment": r.get("comment") or "", "forms": r["forms"]}
                 for r in sorted(keep.values(), key=lambda r: (r["path"], r["line"]))]
        (OUT / f"{target}.json").write_text(json.dumps(cited, ensure_ascii=False, indent=0) + "\n")
        print(target, len(cited), "strings")


if __name__ == "__main__":
    main(sys.argv[1:])
