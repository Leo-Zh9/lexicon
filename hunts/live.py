"""Checks that each confirmed finding's message is still used by the code
at the released tag: downloads the source at that tag, runs Qt's lupdate
over it (the tool projects use to collect their strings) and looks the
message up by context and source text. A translation whose message the
code no longer contains is never shown to anyone, however broken it is.

    hunts/confirm/.venv/bin/python hunts/live.py [target ...]    # writes hunts/live.json

Sources are unpacked into a temporary directory and deleted after each
target. lupdate misses some calls (qApp->translate, classes it cannot
resolve), so a message it does not find counts as live when its text is in
the code; those are listed under text_only to read by hand.
"""

import json
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
import xml.etree.ElementTree as ET
from pathlib import Path

from PySide6 import QtCore

ROOT = Path(__file__).resolve().parent
LUPDATE = Path(QtCore.__file__).parent / "lupdate"


def live_messages(ts: Path) -> set:
    out = set()
    for ctx in ET.parse(ts).getroot().iter("context"):
        name = ctx.findtext("name") or ""
        for m in ctx.iter("message"):
            out.add((name, m.findtext("source") or ""))
    return out


CODE = {".cpp", ".cc", ".cxx", ".c", ".h", ".hh", ".hpp", ".mm", ".m", ".ui", ".qml", ".js", ".py", ".in"}


def fragment(source: str) -> str:
    """The longest run of the source text that a C++ literal, a .ui file and
    a QML string all spell the same way."""
    parts = re.split(r'%L?[0-9]+|%n|["\\\n&<>\'\t]', source)
    return max(parts, key=len).strip()


def in_code(source: str, code: str) -> bool:
    f = fragment(source)
    return len(f) >= 6 and f in code


def check(target: str, findings: list) -> dict:
    repo, ref = findings[0]["repo"], findings[0]["ref"]
    work = Path(tempfile.mkdtemp(prefix=f"lexicon-live-{target}-"))
    try:
        tgz = work / "src.tgz"
        with open(tgz, "wb") as f:
            subprocess.run(["gh", "api", f"repos/{repo}/tarball/{ref}"], check=True, stdout=f)
        src = work / "src"
        with tarfile.open(tgz) as t:
            t.extractall(src, filter="data")
        tgz.unlink()
        out = work / "live.ts"
        subprocess.run([str(LUPDATE), "-silent", "-no-obsolete", str(src), "-ts", str(out)],
                       check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        live = live_messages(out)
        code = "\n".join(p.read_text(errors="ignore") for p in src.rglob("*")
                         if p.is_file() and p.suffix.lower() in CODE)
        # "abc " "def" is one literal to the compiler.
        code = re.sub(r'"\s*\n\s*"|" +"', "", code)
    finally:
        shutil.rmtree(work, ignore_errors=True)
    sources = {src for _, src in live}
    dead, unsure, text_only = [], [], []
    for f in findings:
        if (f["context"], f["source"]) in live or f["source"] in sources:
            continue
        if in_code(f["source"], code):
            text_only.append(f["url"])
            continue
        (dead if len(fragment(f["source"])) >= 6 else unsure).append(f["url"])
    return {"repo": repo, "ref": ref, "lupdate": "6.12.1", "messages_in_code": len(live),
            "dead": sorted(set(dead)), "unsure": sorted(set(unsure)), "text_only": sorted(set(text_only)), "checked": len(findings)}


def main(targets):
    path = ROOT / "live.json"
    result = json.loads(path.read_text()) if path.exists() else {}
    for p in sorted((ROOT / "confirmed").glob("*.jsonl")):
        if targets and p.stem not in targets:
            continue
        findings = [f for f in map(json.loads, open(p)) if f["qt"]["visible"]]
        if findings:
            result[p.stem] = check(p.stem, findings)
            print(p.stem, result[p.stem]["messages_in_code"], "messages in code,",
                  len(result[p.stem]["dead"]), "dead,", len(result[p.stem]["unsure"]), "unsure, of", len(findings), file=sys.stderr)
    path.write_text(json.dumps(result, indent=1) + "\n")


if __name__ == "__main__":
    main(sys.argv[1:])
