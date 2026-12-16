"""For every Qt-confirmed finding, looks up the same message on the
project's default branch today and records whether the shipped defect is
still there. Files are streamed and parsed in memory, not stored.

    python3 hunts/recheck.py > hunts/recheck.json
"""

import json
import subprocess
import sys
import urllib.request
import xml.etree.ElementTree as ET
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent


def gh(path):
    return json.loads(subprocess.run(["gh", "api", path], check=True, capture_output=True, text=True).stdout)


def messages(data: bytes) -> dict:
    out = {}
    for ctx in ET.fromstring(data).iter("context"):
        name = ctx.findtext("name") or ""
        for m in ctx.iter("message"):
            src = m.findtext("source") or ""
            t = m.find("translation")
            if t is None or t.get("type") in ("obsolete", "vanished"):
                continue
            nf = t.findall("numerusform")
            forms = ["".join(f.itertext()) for f in nf] if nf else ["".join(t.itertext())]
            out[(name, src, m.findtext("comment") or "")] = (forms, t.get("type") or "")
    return out


def main():
    result = {}
    for p in sorted((ROOT / "confirmed").glob("*.jsonl")):
        rows = [json.loads(l) for l in open(p)]
        rows = [r for r in rows if r["qt"]["visible"]]
        if not rows:
            continue
        repo = rows[0]["repo"]
        branch = gh(f"repos/{repo}")["default_branch"]
        head = gh(f"repos/{repo}/commits/{branch}")["sha"]
        by_file = defaultdict(list)
        for r in rows:
            by_file[r["path"]].append(r)
        counts = defaultdict(int)
        still = []
        for path, rs in by_file.items():
            url = f"https://raw.githubusercontent.com/{repo}/{head}/{path}"
            try:
                with urllib.request.urlopen(urllib.request.Request(url, headers={"User-Agent": "lexicon-hunt"}), timeout=120) as resp:
                    msgs = messages(resp.read())
            except Exception:
                counts["file_gone_on_branch"] += len(rs)
                continue
            for r in rs:
                cur = msgs.get((r["context"], r["source"], r.get("comment", "")))
                if cur is None:
                    counts["message_gone"] += 1
                elif cur[0] == r["forms"]:
                    counts["unchanged_on_branch"] += 1
                    still.append(r["url"])
                else:
                    counts["changed_on_branch"] += 1
        result[p.stem] = {"repo": repo, "branch": branch, "head": head, **counts, "still_on_branch": still}
        print(p.stem, dict(counts), file=sys.stderr)
    print(json.dumps(result, indent=1))


if __name__ == "__main__":
    main()
