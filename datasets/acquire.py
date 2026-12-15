"""Download the evaluation datasets at pinned commits and write manifests.

Files go to datasets/cache/ (git-ignored; not redistributed). Manifests in
datasets/manifests/ record upstream, commits, paths, sizes, hashes and the
locale distribution, so a run can be checked against them.

    python3 datasets/acquire.py [--dataset NAME] [--verify]
"""

import argparse
import hashlib
import json
import re
import subprocess
import sys
import urllib.request
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parent
CACHE = ROOT / "cache"
RAW = "https://raw.githubusercontent.com/{repo}/{commit}/{path}"


def fetch(url: str) -> bytes:
    req = urllib.request.Request(url, headers={"User-Agent": "lexicon-dataset-acquire"})
    with urllib.request.urlopen(req, timeout=60) as r:
        return r.read()


def list_dir(repo: str, commit: str, path: str) -> list[str]:
    out = subprocess.run(["gh", "api", f"repos/{repo}/contents/{path}?ref={commit}", "--jq", ".[].name"],
                         check=True, capture_output=True, text=True).stdout
    return sorted(out.split())


def unit_counts(data: bytes, fmt: str) -> dict:
    """Counts units and finished translations without the Go parser, as a
    cross-check that does not share its code."""
    root = ET.fromstring(data)
    total = done = 0
    if fmt == "ts":
        for m in root.iter("message"):
            t = m.find("translation")
            if t is not None and t.get("type") in ("obsolete", "vanished"):
                continue
            total += 1
            if t is not None and t.get("type") is None and "".join(t.itertext()).strip():
                done += 1
    else:
        ns = {"x": "urn:oasis:names:tc:xliff:document:1.2"}
        for u in root.iterfind(".//x:trans-unit", ns):
            total += 1
            t = u.find("x:target", ns)
            if t is not None and "".join(t.itertext()).strip():
                done += 1
    return {"units": total, "translated": done}


def acquire(name: str, src: dict, verify: bool) -> dict:
    manifest = {k: src[k] for k in src if k != "releases"}
    manifest["dataset"] = name
    manifest["releases"] = []
    for rel in src["releases"]:
        commit = rel["commit"]
        files = []
        if src["format"] == "ts":
            pat = re.compile(src["locale_pattern"])
            for fn in list_dir(src["repo"], commit, src["locale_dir"]):
                m = pat.match(fn)
                if m:
                    files.append((m.group("locale"), f"{src['locale_dir']}/{fn}"))
        else:
            files.append((src["source_locale"], src["source_path"]))
            for loc in src["locales"]:
                files.append((loc, src["locale_paths"].format(locale=loc)))
        entries = []
        for loc, path in files:
            role = "source" if path == src["source_path"] else "translation"
            if role == "translation" and loc in src.get("exclude_locales", []):
                continue
            dest = CACHE / name / rel["name"] / path
            if dest.exists() and not verify:
                data = dest.read_bytes()
            else:
                data = fetch(RAW.format(repo=src["repo"], commit=commit, path=path))
                dest.parent.mkdir(parents=True, exist_ok=True)
                if dest.exists() and dest.read_bytes() != data:
                    sys.exit(f"{dest}: cached copy differs from upstream at {commit}")
                dest.write_bytes(data)
            e = {"locale": loc, "role": role, "path": path, "cache": str(dest.relative_to(ROOT)),
                 "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()}
            e.update(unit_counts(data, src["format"]))
            entries.append(e)
        hashes = [e["sha256"] for e in entries]
        if len(set(hashes)) != len(hashes):
            sys.exit(f"{name} {rel['name']}: two files with identical content; check the cache layout")
        manifest["releases"].append({"name": rel["name"], "commit": commit, "files": entries})
        print(f"{name} {rel['name']}: {len(entries)} files", file=sys.stderr)
    return manifest


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--dataset")
    ap.add_argument("--verify", action="store_true", help="re-download and compare with the cache")
    args = ap.parse_args()
    sources = json.loads((ROOT / "sources.json").read_text())
    for name, src in sources.items():
        if args.dataset and name != args.dataset:
            continue
        m = acquire(name, src, args.verify)
        out = ROOT / "manifests" / f"{name}.json"
        out.write_text(json.dumps(m, indent=1, ensure_ascii=False) + "\n")
        print(f"wrote {out.relative_to(ROOT.parent)}", file=sys.stderr)


if __name__ == "__main__":
    main()
