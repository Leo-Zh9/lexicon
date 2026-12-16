"""Rewrites the hunt tables in results/hunt.md and README.md from the data."""

import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
g = json.loads((ROOT / "site/data/gallery.json").read_text())
rc = json.loads((ROOT / "hunts/recheck.json").read_text())
T = dict(files=0, translated=0, findings=0, confirmed=0, still=0, reportable=0)
full, short = [], []
for p in g["projects"]:
    still = len(rc.get(p["id"], {}).get("still_on_branch", []))
    full.append(f"| {p['name']} | {p['release']} | {p['files']} | {p['translated']:,} | {p['findings']:,} | {p['confirmed']:,} | {still:,} | {p['reportable']:,} | {p['languages']} | {p['platform']} |")
    if p["reportable"]:
        short.append(f"| {p['name']} | {p['release']} | {p['reportable']:,} | {p['languages']} |")
    for k, v in dict(files=p["files"], translated=p["translated"], findings=p["findings"], confirmed=p["confirmed"], still=still, reportable=p["reportable"]).items():
        T[k] += v
full.append(f"| **all ({len(g['projects'])} projects)** | | **{T['files']:,}** | **{T['translated']:,}** | **{T['findings']:,}** | **{T['confirmed']:,}** | **{T['still']:,}** | **{T['reportable']:,}** | | |")
tables = {
    "results/hunt.md": "| project | release | files | finished translations | validator errors | shown by Qt | still on default branch | reported strings | languages | fix path |\n|---|---|---|---|---|---|---|---|---|---|\n" + "\n".join(full),
    "README.md": "| project | release | strings | languages |\n|---|---|---|---|\n" + "\n".join(short),
}
for f, t in tables.items():
    s = (ROOT / f).read_text()
    s = re.sub(r"<!-- table:start -->.*?<!-- table:end -->", "<!-- table:start -->\n" + t + "\n<!-- table:end -->", s, flags=re.S)
    (ROOT / f).write_text(s)
print(T, len(g["projects"]))
