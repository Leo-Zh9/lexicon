"""Collects what each target project says about AI-written contributions,
before anything is drafted for it: AI_POLICY.md, AGENTS.md, CONTRIBUTING,
issue forms and pull request templates, in the repository and in the
organisation's .github repository. Writes every matching line with its
source to hunts/policies.json; the verdict for each project is set by hand
in the same file after reading them.

    python3 hunts/policy.py [target ...]
"""

import base64
import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent
NAMES = ["AI_POLICY.md", "AGENTS.md", "CLAUDE.md", "CONTRIBUTING.md", "CONTRIBUTING", "CODE_OF_CONDUCT.md", "README.md",
         ".github/CONTRIBUTING.md", ".github/AGENTS.md", ".github/AI_POLICY.md", ".github/pull_request_template.md",
         ".github/PULL_REQUEST_TEMPLATE.md", "docs/CONTRIBUTING.md"]
HIT = re.compile(r"\bAI\b|\bLLMs?\b|generative|ChatGPT|Copilot|machine[- ]generated|\bagents?\b|Assisted-by|Claude", re.I)


def gh(path):
    r = subprocess.run(["gh", "api", path], capture_output=True, text=True)
    return json.loads(r.stdout) if r.returncode == 0 else None


def text(repo, path):
    item = gh(f"repos/{repo}/contents/{path}")
    if isinstance(item, dict) and item.get("content"):
        return base64.b64decode(item["content"]).decode("utf-8", "ignore")
    return None


def files(repo):
    out = list(NAMES)
    for d in (".github/ISSUE_TEMPLATE", ".github/PULL_REQUEST_TEMPLATE"):
        listing = gh(f"repos/{repo}/contents/{d}")
        if isinstance(listing, list):
            out += [f"{d}/{x['name']}" for x in listing if x["type"] == "file"]
    return out


def scan(repo):
    hits = []
    org = repo.split("/")[0]
    for where in (repo, f"{org}/.github"):
        for path in files(where):
            t = text(where, path)
            if not t:
                continue
            for i, line in enumerate(t.splitlines(), 1):
                if HIT.search(line):
                    hits.append({"file": f"{where}/{path}", "line": i, "text": line.strip()[:300]})
    return hits


def main(targets):
    out = ROOT / "policies.json"
    data = json.loads(out.read_text()) if out.exists() else {}
    for p in sorted((ROOT / "manifests").glob("*.json")):
        name = p.stem
        if targets and name not in targets:
            continue
        repo = json.loads(p.read_text())["repo"]
        entry = data.get(name, {})
        entry.update(repo=repo, hits=scan(repo))
        entry.setdefault("verdict", "unread")
        data[name] = entry
        print(name, repo, len(entry["hits"]), "lines", file=sys.stderr)
    out.write_text(json.dumps(data, indent=1, ensure_ascii=False) + "\n")


if __name__ == "__main__":
    main(sys.argv[1:])
