"""Writes one draft issue per project from the confirmed hunt findings:
hunts/reports/<target>.md (the issue) and <target>.csv (every string, to
attach). Only findings Qt showed as visible, still unchanged on the default
branch, with a non-empty source, and not the harmless %n-for-%1 case.

    python3 hunts/drafts.py
"""

import csv
import json
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent
LEXICON = "https://github.com/Leo-Zh9/lexicon"

PROJECTS = {
    "keepassxc": {"name": "KeePassXC", "template": "bug_report.yml", "platform": "Transifex",
                  "fix": "The files are pulled from Transifex before each release, so these need fixing there by each language's team; a PR here would be overwritten."},
    "qbittorrent": {"name": "qBittorrent", "template": "bug_report.yml", "platform": "Transifex",
                    "fix": "Translations come from Transifex (CONTRIBUTING.md), so the fix belongs there; editing the .ts files here would be undone by the next sync."},
    "nextcloud-desktop": {"name": "Nextcloud desktop client", "template": "BUG_REPORT.yml", "platform": "Transifex",
                          "fix": "Same kind of problem as #9558, which was fixed on Transifex. Transifex now warns about broken placeholders, but these were already in place or got past the warning."},
    "musescore": {"name": "MuseScore", "template": "bug-report.yml", "platform": "Transifex",
                  "fix": "Translations come from Transifex through the weekly workflow, so they need fixing there."},
    "mumble": {"name": "Mumble", "template": "bug_report.yml", "platform": "Hosted Weblate",
               "fix": "Translations come from Hosted Weblate. Weblate's Qt format check (the `qt-format` and `qt-plural-format` flags on the component) flags this kind of mismatch for translators."},
    "flameshot": {"name": "Flameshot", "template": "bug-report.yaml", "platform": "Hosted Weblate",
                  "fix": "Translations come from Hosted Weblate. Weblate's Qt format check (the `qt-format` flag on the component) flags this kind of mismatch for translators."},
    "shotcut": {"name": "Shotcut", "template": "bug_report.md", "platform": "Transifex",
                "fix": "Translations come from Transifex, so they need fixing there."},
    "freecad": {"name": "FreeCAD", "template": "1-FUNCTIONAL_PROBLEM_REPORT.yml", "platform": "Crowdin",
                "fix": "Translations come from Crowdin, so they need fixing there; Crowdin's QA check for placeholders can flag them for translators."},
    "qgis": {"name": "QGIS", "template": "10_bug_report.yml", "platform": "Transifex",
             "fix": "Translations come from Transifex, so they need fixing there; most of them are in one language."},
    "mixxx": {"name": "Mixxx", "template": "bug.yaml", "platform": "Transifex",
              "fix": "Translations come from Transifex (.tx), so they need fixing there."},
    "pcsx2": {"name": "PCSX2", "template": "app_bug_report.yaml", "platform": "Crowdin",
              "fix": "Translations come from Crowdin, so they need fixing there. Several source strings use {} for fmt, and translations that turned it into %1 lose the value."},
    "tiled": {"name": "Tiled", "template": "bug_report.yaml", "platform": "Hosted Weblate",
              "fix": "Translations come from Hosted Weblate, whose Qt format check (`qt-format`, `qt-plural-format`) flags these for translators."},
    "copyq": {"name": "CopyQ", "template": "bug_report.md", "platform": "Hosted Weblate",
              "fix": "Translations come from Hosted Weblate, whose Qt format check flags these for translators."},
    "nheko": {"name": "Nheko", "template": "bug_report.yaml", "platform": "Weblate (weblate.nheko.im)",
              "fix": "Translations come from Nheko's Weblate, whose Qt format check flags these for translators."},
    "sigil": {"name": "Sigil", "template": "bug_report.yml", "platform": "Transifex",
              "fix": "Translations come from Transifex, so they need fixing there."},
    "mudlet": {"name": "Mudlet", "template": "01-bug-report.md", "platform": "Crowdin",
               "fix": "Translations come from Crowdin, so they need fixing there."},
    "texstudio": {"name": "TeXstudio", "template": "bug.md", "platform": "repository",
                  "fix": "The translation files are updated in this repository."},
    "hydrogen": {"name": "Hydrogen", "template": "bug_report.md", "platform": "repository",
                 "fix": "The translation files live in this repository; the fixes are mechanical."},
    "pcmanfm-qt": {"name": "PCManFM-Qt", "template": "bug_report.md", "platform": "LXQt Weblate",
                   "fix": "Translations come from LXQt's Weblate, so they need fixing there."},
    "duckstation": {"name": "DuckStation", "template": "(none)", "platform": "repository",
                    "fix": "Translations are updated through pull requests to this repository."},
    "lxqt-runner": {"name": "LXQt runner", "template": "bug_report.md", "platform": "LXQt Weblate",
                    "fix": "Translations come from LXQt's Weblate."},
    "lxqt-panel": {"name": "LXQt panel", "template": "bug_report.md", "platform": "LXQt Weblate",
                   "fix": "Translations come from LXQt's Weblate."},
    "qtox": {"name": "qTox", "template": "(none)", "platform": "Weblate",
             "fix": "Translations come from Weblate (.weblate); its `qt-format` check flags this kind of mismatch."},
}

KIND = {
    "placeholder_missing": "placeholder missing or mistyped",
    "placeholder_extra": "placeholder the code never fills",
    "plural_count_missing": "plural form without the count",
    "plural_forms": "too few plural forms, English shown",
    "markup_unbalanced": "broken rich-text tags",
    "empty_form": "empty form",
}


DESCRIBE = {
    "placeholder_missing": "have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value",
    "placeholder_extra": "have a placeholder the code never fills, so users see `%1` or `%n` as text",
    "plural_count_missing": "are plural forms that leave out or mistype the count",
    "plural_forms": "are plural messages with fewer forms than Qt uses for the language, so Qt shows the English text instead",
    "markup_unbalanced": "also break rich-text tags",
    "empty_form": "have an empty form",
}


def not_live(target):
    """Findings whose message the code at the tag no longer uses, that
    live.py could not place, or that excluded.json rules out."""
    path = ROOT / "live.json"
    t = json.loads(path.read_text()).get(target, {}) if path.exists() else {}
    # Findings ruled out by reading the code by hand, with the reason.
    hand = json.loads((ROOT / "excluded.json").read_text()).get(target, {}) if (ROOT / "excluded.json").exists() else {}
    return set(t.get("dead", [])) | set(t.get("unsure", [])) | set(hand)


def reportable(r, still, dead=frozenset()):
    harmless = (r.get("numerus") and r["issue"]["rule"] == "placeholder_missing" and any("%n" in f for f in r["forms"])
                and "%1" in r["source"] and "%n" not in r["source"])
    return r["qt"]["visible"] and r["url"] in still and r["url"] not in dead and r["source"].strip() and not harmless


def example(r):
    s = next(x for x in r["qt"]["renderings"] if x["problems"])
    n = f" (n = {s['n']})" if s["n"] is not None else ""
    return s["english"].replace("\n", " ")[:110], s["shown"].replace("\n", " ")[:110], n


def main():
    recheck = json.loads((ROOT / "recheck.json").read_text())
    policies = json.loads((ROOT / "policies.json").read_text()) if (ROOT / "policies.json").exists() else {}
    out = ROOT / "reports"
    out.mkdir(exist_ok=True)
    summary = {}
    for target, meta in PROJECTS.items():
        still = set(recheck[target]["still_on_branch"])
        dead = not_live(target)
        rows = [r for r in map(json.loads, open(ROOT / "confirmed" / f"{target}.jsonl")) if reportable(r, still, dead)]
        if not rows:
            continue
        # One entry per translated string (a plural message can fail in
        # several forms).
        strings = {}
        for r in rows:
            strings.setdefault((r["path"], r["line"]), r)
        by_locale = defaultdict(list)
        for r in strings.values():
            by_locale[r["locale"]].append(r)
        kinds = defaultdict(int)
        for r in strings.values():
            kinds[r["issue"]["rule"]] += 1
        ref, repo = rows[0]["ref"], rows[0]["repo"]
        with open(out / f"{target}.csv", "w", newline="") as f:
            w = csv.writer(f)
            w.writerow(["locale", "file", "line", "link", "problem", "english", "translation", "what Qt shows"])
            for r in sorted(strings.values(), key=lambda r: (r["locale"], r["line"])):
                en, shown, n = example(r)
                w.writerow([r["locale"], r["path"], r["line"], r["url"], KIND.get(r["issue"]["rule"], r["issue"]["rule"]),
                            r["source"].replace("\n", " "), " | ".join(r["forms"]).replace("\n", " "), shown + n])
        locales = sorted(by_locale, key=lambda l: -len(by_locale[l]))
        # Examples: the most affected languages, one string each.
        ex = [example(by_locale[l][0]) + (l,) for l in locales[:3]]
        lines = [
            f"<!-- draft for {repo}, template: {meta['template']}; fix path: {meta['platform']} -->",
            f"<!-- AI policy: {policies.get(target, {}).get('verdict', 'unread')} -->",
            f"**Title:** {len(strings)} translations in {ref} show placeholders Qt can't fill ({len(by_locale)} languages)",
            "",
            "### Describe the bug",
            "",
            f"In the translation files shipped with {ref}, {len(strings)} translated strings in {len(by_locale)} languages don't show what the English shows: "
            + "; ".join(f"{v} {DESCRIBE[k]}" for k, v in sorted(kinds.items(), key=lambda x: -x[1])) + ".",
            "",
            "### What users see",
            "",
            "| language | English | translation as shown |",
            "|---|---|---|",
        ]
        for en, shown, n, l in ex:
            lines.append(f"| {l} | {en} | {shown}{n} |")
        lines += [
            "",
            "«A», «B» stand for the values the code passes with `arg()`.",
            "",
            "### Affected strings",
            "",
            "| language | strings | first few |",
            "|---|---|---|",
        ]
        for l in locales:
            rs = sorted(by_locale[l], key=lambda r: r["line"])
            links = ", ".join(f"[L{r['line']}]({r['url']})" for r in rs[:5]) + (" …" if len(rs) > 5 else "")
            lines.append(f"| {l} | {len(rs)} | {links} |")
        lines += [
            "",
            "The attached CSV lists every string with its file, line, English text, translation and what Qt shows. "
            + "; ".join(f"{v} {KIND.get(k, k)}" for k, v in sorted(kinds.items(), key=lambda x: -x[1])) + ".",
            "",
            "### How I checked",
            "",
            f"I compiled each shipped .ts file at {ref} with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. "
            f"Each one shows a raw marker, loses a value, or falls back to English. All {len(strings)} are still the same on `{recheck[target]['branch']}` as of {recheck[target]['head'][:8]}.",
            "",
            "### Fix",
            "",
            meta["fix"],
            "",
            f"Found while bug hunting translation files with lexicon ({LEXICON}), a tool I built.",
        ]
        (out / f"{target}.md").write_text("\n".join(lines) + "\n")
        summary[target] = {"repo": repo, "ref": ref, "platform": meta["platform"], "findings": len(rows), "strings": len(strings),
                           "languages": len(by_locale), "kinds": dict(kinds)}
        print(f"{target:18} {len(strings):4} strings in {len(by_locale):2} languages via {meta['platform']}")
    (out / "summary.json").write_text(json.dumps(summary, indent=1) + "\n")


if __name__ == "__main__":
    main()
