"""Shows what users see for each hunt finding, using Qt itself.

Each shipped .ts file is compiled with Qt's lrelease into a .qm, loaded into
a QTranslator, and the message is looked up through
QCoreApplication.translate, the same call tr() makes. Qt substitutes %n for
plural messages. Arguments the code passes with QString::arg() are then
filled the way arg() does it: each call replaces every occurrence of the
lowest-numbered marker left in the string. The English source goes through
the same steps, so the two renderings can be compared.

    hunts/confirm/.venv/bin/python hunts/confirm/confirm.py hunts/findings/keepassxc.jsonl > hunts/confirmed/keepassxc.jsonl
"""

import json
import re
import subprocess
import sys
import tempfile
from pathlib import Path

import os

os.environ.setdefault("QT_QPA_PLATFORM", "offscreen")
from PySide6 import QtCore, QtGui  # noqa: E402

ROOT = Path(__file__).resolve().parents[1]
LRELEASE = Path(QtCore.__file__).parent / "lrelease"
MARK = re.compile(r"%L?([1-9][0-9]?)")
COUNTS = [0, 1, 2, 3, 5, 11, 21, 101]
VALUES = ["«A»", "«B»", "«C»", "«D»", "«E»", "«F»", "«G»", "«H»", "«I»"]

app = QtGui.QGuiApplication([])
_loaded: dict[str, QtCore.QTranslator] = {}
_tmp = Path(tempfile.mkdtemp(prefix="lexicon-qm-"))


def translator(manifest_target: str, path: str) -> QtCore.QTranslator:
    key = f"{manifest_target}/{path}"
    if key not in _loaded:
        ts = ROOT / "cache" / manifest_target / path
        qm = _tmp / (key.replace("/", "_") + ".qm")
        subprocess.run([str(LRELEASE), "-silent", str(ts), "-qm", str(qm)], check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        t = QtCore.QTranslator()
        if not t.load(str(qm)):
            raise RuntimeError(f"could not load {qm}")
        for old in _loaded.values():
            QtCore.QCoreApplication.removeTranslator(old)
        _loaded.clear()
        _loaded[key] = t
    QtCore.QCoreApplication.installTranslator(_loaded[key])
    return _loaded[key]


def dice(a: str, b: str) -> float:
    """Trigram overlap, to tell an English copy ("%1 seconds ago" for
    "%1 second(s) ago") from a translation."""
    ta = {a.lower()[i:i + 3] for i in range(len(a) - 2)}
    tb = {b.lower()[i:i + 3] for i in range(len(b) - 2)}
    return 2 * len(ta & tb) / (len(ta) + len(tb)) if ta and tb else float(a.strip() == b.strip())


def arg_fill(text: str, n_args: int) -> str:
    """QString::arg(), called once per argument in order."""
    for i in range(n_args):
        nums = [int(m.group(1)) for m in MARK.finditer(text)]
        if not nums:
            break
        low = min(nums)
        text = re.sub(rf"%L?{low}(?![0-9])", VALUES[i], text)
    return text


def rich(text: str) -> dict:
    """Lays rich text out the way a QLabel does and measures what shows:
    the share of characters in bold, the linked texts, and any tags left
    as visible text."""
    doc = QtGui.QTextDocument()
    doc.setHtml(text)
    plain = doc.toPlainText()
    bold = linked = 0
    anchors = []
    block = doc.begin()
    while block.isValid():
        it = block.begin()
        while not it.atEnd():
            frag = it.fragment()
            fmt = frag.charFormat()
            n = len(frag.text())
            if fmt.fontWeight() >= QtGui.QFont.Weight.Bold:
                bold += n
            if fmt.isAnchor():
                linked += n
                anchors.append(fmt.anchorHref())
            it += 1
        block = block.next()
    total = max(1, len(plain))
    return {"bold": bold / total, "linked": linked / total, "anchors": anchors, "tags_as_text": "<" in plain and ">" in plain}


def markup_problems(en: str, tr: str) -> list[str]:
    a, b = rich(en), rich(tr)
    out = []
    if b["bold"] - a["bold"] > 0.25:
        out.append(f"{round(b['bold'] * 100)}% of the text bold, {round(a['bold'] * 100)}% in English")
    elif a["bold"] > 0 and b["bold"] == 0:
        # Lost emphasis is real broken markup but barely matters to users.
        out.append("minor: no bold text where the English has some")
    if a["anchors"] and set(a["anchors"]) != set(b["anchors"]):
        out.append("links differ from the English")
    elif a["linked"] and b["linked"] < 0.3 * a["linked"]:
        out.append("link text mostly gone")
    if b["tags_as_text"] and not a["tags_as_text"]:
        out.append("tags shown as text")
    return out


def render(context, source, comment, n):
    return QtCore.QCoreApplication.translate(context, source, comment or None, n)


def main(path):
    for line in open(path):
        f = json.loads(line)
        translator(f["target"], f["path"])
        n_args = len({m.group(1) for m in MARK.finditer(f["source"])})
        counts = COUNTS if f.get("numerus") else [-1]
        shown = []
        for n in counts:
            tr = arg_fill(render(f["context"], f["source"], f.get("comment"), n), n_args)
            QtCore.QCoreApplication.removeTranslator(_loaded[f"{f['target']}/{f['path']}"])
            en = arg_fill(render(f["context"], f["source"], f.get("comment"), n), n_args)
            QtCore.QCoreApplication.installTranslator(_loaded[f"{f['target']}/{f['path']}"])
            problems = []
            leftover = re.findall(r"%L?[0-9]+|٪\s?[0-9n]|[0-9]\s?[%٪]|\$[0-9]|%\s[0-9n]|%n", tr)
            # Percentages the English text also shows ("100%" as "%100") are
            # text, not markers.
            pct = set(re.findall(r"([0-9]+)\s?%", en))
            leftover = [x for x in leftover if not (re.sub(r"[^0-9]", "", x) in pct and re.sub(r"[^0-9]", "", x))]
            if leftover:
                problems.append("shows " + ", ".join(sorted(set(leftover))))
            for v in VALUES[:n_args]:
                if v in en and v not in tr:
                    problems.append(f"drops argument {VALUES.index(v) + 1}")
            if n >= 0 and str(n) in en and str(n) not in tr and n not in (0, 1, 2):
                problems.append(f"no count for n={n}")
            # Falling back to English hides nothing when the translation was
            # English to begin with (copied or lightly reworded).
            copy = all(all(c.isascii() for c in fm if c.isalpha()) and dice(fm, f["source"]) >= 0.6 for fm in f["forms"])
            if tr == en and f["forms"] and tr not in f["forms"] and not copy:
                problems.append("falls back to English")
            if f["issue"]["rule"] == "markup_unbalanced":
                problems += markup_problems(en, tr)
            shown.append({"n": n if n >= 0 else None, "english": en, "shown": tr, "problems": problems})
        f["qt"] = {"qt_version": QtCore.qVersion(), "renderings": shown,
                   "visible": any(p for s in shown for p in s["problems"] if not p.startswith("minor:"))}
        print(json.dumps(f, ensure_ascii=False))


if __name__ == "__main__":
    main(sys.argv[1])
