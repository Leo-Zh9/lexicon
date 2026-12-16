"""Downloads the shipped .ts files of each hunt target at its release tag,
pinned to the tag's commit, into hunts/cache/ (git-ignored), and writes
hunts/manifests/<target>.json with paths, sizes and sha256.

    python3 hunts/fetch.py [target ...]
"""

import hashlib
import json
import subprocess
import sys
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent
MAX_BYTES = 16 << 20


def gh(path):
    return json.loads(subprocess.run(["gh", "api", path], check=True, capture_output=True, text=True).stdout)


def main(names):
    targets = json.loads((ROOT / "targets.json").read_text())
    for name, t in targets.items():
        if names and name not in names:
            continue
        commit = gh(f"repos/{t['repo']}/commits/{t['ref']}")["sha"]
        listing = gh(f"repos/{t['repo']}/contents/{t['dir']}?ref={commit}")
        files = []
        for e in sorted(listing, key=lambda e: e["name"]):
            if not e["name"].endswith(".ts"):
                continue
            path = f"{t['dir']}/{e['name']}"
            entry = {"path": path, "bytes": e["size"], "role": "source" if e["name"] == t["source"] else "translation"}
            if e["size"] > MAX_BYTES:
                entry["skipped"] = "larger than the parser's 16 MB limit"
                files.append(entry)
                continue
            dest = ROOT / "cache" / name / path
            if not dest.exists():
                url = f"https://raw.githubusercontent.com/{t['repo']}/{commit}/{path}"
                req = urllib.request.Request(url, headers={"User-Agent": "lexicon-hunt"})
                with urllib.request.urlopen(req, timeout=120) as r:
                    data = r.read()
                dest.parent.mkdir(parents=True, exist_ok=True)
                dest.write_bytes(data)
            entry["sha256"] = hashlib.sha256(dest.read_bytes()).hexdigest()
            entry["cache"] = str(dest.relative_to(ROOT))
            files.append(entry)
        m = {"target": name, **t, "commit": commit, "files": files}
        (ROOT / "manifests" / f"{name}.json").write_text(json.dumps(m, indent=1) + "\n")
        print(f"{name} {t['ref']} {commit[:8]}: {len(files)} files, {sum(f['bytes'] for f in files) / 1e6:.1f} MB", file=sys.stderr)


if __name__ == "__main__":
    main(set(sys.argv[1:]))
