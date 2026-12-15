"""Hand labels for every error the validator raised on shipped KeePassXC
2.8.0 translations (results/raw/natural-defects-run2.jsonl). Each finding was read
in full; the rules below write those judgements down so they can be checked.

real:      the shipped text shows the wrong thing to users (a literal marker,
           a missing value, broken formatting, a missing plural form).
harmless:  structurally wrong but displays correctly.
false_pos: not a defect.
"""

import collections
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
NOTES = {
    "plural_forms": "Qt's numerus rule for Khmer has 2 forms; the file has 1 (CLDR has 1). For n != 1 Qt has no form to show.",
    "placeholder_missing": "the value is not shown; lookalikes (٪1, 1%, $1, % 1, local digits) are shown literally",
    "plural_count_missing": "the count is missing or written with a lookalike in a form that covers several numbers",
    "placeholder_extra": "a marker the code never fills is shown literally",
    "markup_unbalanced": "rich text is closed in the wrong place or not opened",
}


def label(r):
    rule, loc, src, forms = r["issue"]["rule"], r["locale"], r["source"], r["forms"]
    if rule == "placeholder_extra" and loc == "tr" and "%10" in forms[0] and "10%" in src:
        return "false_pos", "Turkish writes the percent sign before the number; the string has no placeholders"
    if rule == "markup_unbalanced" and loc == "ro":
        return "false_pos", "only </p></body></html> are missing, which HTML allows to omit"
    if loc == "et" and src.startswith("over %1 year"):
        return "harmless", "%n is used where the source has %1; both carry the same number at runtime"
    return "real", NOTES[rule]


def main():
    rows = [json.loads(l) for l in open(ROOT / "results/raw/natural-defects-run2.jsonl")]
    rows = [r for r in rows if r["dataset"] == "keepassxc"]
    out = []
    for r in rows:
        lab, note = label(r)
        out.append({**r, "label": lab, "note": note})
    (ROOT / "results/labels/natural-defects-keepassxc-2.8.0.jsonl").write_text("".join(json.dumps(o, ensure_ascii=False) + "\n" for o in out))
    c = collections.Counter(o["label"] for o in out)
    strings = {(o["locale"], o["key"]) for o in out if o["label"] == "real"}
    by_rule = collections.Counter(o["issue"]["rule"] for o in out if o["label"] == "real")
    locales = collections.Counter(o["locale"] for o in out if o["label"] == "real")
    summary = {"findings": len(out), "labels": c, "precision_structural": round((c["real"] + c["harmless"]) / len(out), 4),
               "precision_visible": round(c["real"] / len(out), 4), "real_strings": len(strings), "real_locales": len(locales),
               "real_by_rule": by_rule, "real_by_locale": locales}
    json.dump(summary, sys.stdout, ensure_ascii=False, indent=1)
    (ROOT / "results/labels/natural-defects-summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1) + "\n")


if __name__ == "__main__":
    main()
