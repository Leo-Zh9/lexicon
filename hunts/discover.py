"""Finds Qt .ts translation folders in candidate repositories at their
latest release tag, from git trees only (no downloads).

    python3 hunts/discover.py owner/repo ...
"""

import json
import re
import subprocess
import sys
from collections import Counter

LOCALE = re.compile(r"[_.-]([a-z]{2,3}([_-][A-Za-z]{2,4})?(@[A-Za-z]+)?)\.ts$")


def gh(path):
    r = subprocess.run(["gh", "api", path], capture_output=True, text=True)
    return json.loads(r.stdout) if r.returncode == 0 else None


for repo in sys.argv[1:]:
    rel = gh(f"repos/{repo}/releases/latest")
    ref = rel["tag_name"] if rel else None
    if not ref:
        tags = gh(f"repos/{repo}/tags?per_page=1") or []
        ref = tags[0]["name"] if tags else None
    if not ref:
        print(f"{repo}: no release or tag")
        continue
    tree = gh(f"repos/{repo}/git/trees/{ref}?recursive=1")
    if not tree:
        print(f"{repo} {ref}: no tree")
        continue
    dirs = Counter()
    for e in tree["tree"]:
        p = e["path"]
        if e["type"] == "blob" and LOCALE.search(p) and "node_modules" not in p:
            dirs[p.rsplit("/", 1)[0] if "/" in p else "."] += 1
    best = [(d, n) for d, n in dirs.most_common(3) if n >= 5]
    print(f"{repo} {ref}: " + (", ".join(f"{d} ({n})" for d, n in best) if best else "no TS folder"))
