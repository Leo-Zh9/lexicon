"""Builds the KeePassXC and qBittorrent issues (title and body in each
project's bug form) from hunts/reports/<target>.csv.

Usage: python hunts/issue_forms.py
"""

import csv
import json
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent
CREDIT = "Found while bug hunting translation files with lexicon, a tool I built."
RECHECK = json.loads((ROOT / "recheck.json").read_text())


def load(target):
    rows = list(csv.DictReader(open(ROOT / "reports" / f"{target}.csv")))
    by = defaultdict(list)
    for r in rows:
        by[r["locale"]].append(r)
    return rows, by


def cut(s, n=70):
    s = s.replace("|", "\\|").replace("\n", " ")
    return s if len(s) <= n else s[: n - 1] + "…"


def example(rows, locale, english):
    return next(r for r in rows if r["locale"] == locale and r["english"].startswith(english))


def table(picks):
    out = ["| language | English | what is shown |", "|---|---|---|"]
    for r in picks:
        out.append(f"| {r['locale']} | {cut(r['english'])} | {cut(r['what Qt shows'].split(' (n = ')[0])} |")
    return out


def details(by, tag, rows_filter=None):
    out = [f"<details><summary>All affected strings by language (links to the line in {tag})</summary>", ""]
    for l in sorted(by, key=lambda l: (-len(by[l]), l)):
        rs = sorted((r for r in by[l] if rows_filter is None or rows_filter(r)), key=lambda r: int(r["line"]))
        if rs:
            out += [f"**{l}** ({len(rs)}): " + ", ".join(f"[L{r['line']}]({r['link']})" for r in rs), ""]
    return out + ["</details>"]


def keepassxc():
    rows, by = load("keepassxc")
    head = RECHECK["keepassxc"]["head"][:9]
    km = [r for r in rows if r["locale"] == "km" and r["problem"].startswith("too few plural forms")]
    rest = [r for r in rows if r not in km]
    rest_by = defaultdict(list)
    for r in rest:
        rest_by[r["locale"]].append(r)
    top = ", ".join(f"{l} {len(v)}" for l, v in sorted(rest_by.items(), key=lambda kv: -len(kv[1]))[:4])
    title = (f"Khmer plural messages always show in English, and {len(rest)} translated strings "
             f'show "1%", "% 1" or "٪n" instead of values')
    picks = [example(rows, "ar", "The database file \"%1\" was modified externally"),
             example(rows, "sk", "Expires in <b>%n</b>"),
             example(rows, "th", "Imported from %1"),
             example(rows, "fr", "Failed to parse CSV file")]
    L = [
        "### Have you searched for an existing issue?", "",
        "- [x] Yes, I tried searching and reviewed the pinned issues", "",
        "### Brief Summary", "",
        "I compiled each 2.8.0 `.ts` file with Qt's lrelease and looked the strings up through QTranslator, the way KeePassXC loads them. Two problems:", "",
        f"1. **Khmer: {len(km)} plural messages always show in English.** Qt's plural rules (`numerus.cpp` in qttools) give Khmer two forms, like English. "
        "Transifex follows CLDR, which gives Khmer one, so `keepassxc_km.ts` has a single `<numerusform>` per message and Qt ignores the translation at every count. "
        "The Khmer team can't fix this on Transifex, which only offers one form. Khmer doesn't change words for number, so copying the one form into a second when the files are pulled would fix all of them.",
        f"2. **{len(rest)} strings in {len(rest_by)} languages have placeholders Qt can't fill** ({top}, …). Users see `1%`, `% 1`, `$1` or `٪n` instead of the file name or number. These need fixing on Transifex by each language team.", "",
        *table(picks), "",
        "### Steps to Reproduce", "",
        "1. Settings → General → Basic Settings → Language: Khmer, then restart KeePassXC.",
        "2. Open a database, select an entry and press Delete.",
        '3. The confirmation reads "Do you really want to move 1 entry(s) to the recycle bin?" in English, though `keepassxc_km.ts` has a Khmer translation for it. The TOTP dialog\'s "Expires in **n** second(s)" is English too.',
        '4. With Language: Slovak, the same TOTP dialog reads "Uplynie v **% n** sekunda (s)" instead of the seconds left.', "",
        "### Expected Versus Actual Behavior", "",
        "Expected: the translated text with the file name or number filled in. Actual: English (Khmer), or the placeholder shown as text (the other languages).", "",
        "### KeePassXC Debug Information", "",
        "```text", f"KeePassXC 2.8.0. The same strings are unchanged on develop at {head}.", "Checked with Qt 6.12.1 lrelease and QTranslator.", "```", "",
        "### Operating System", "", "All (the strings are in the shipped translation files)", "",
        *details(by, "2.8.0"), "",
        CREDIT,
    ]
    return "keepassxc", title, L


def qbittorrent():
    rows, by = load("qbittorrent")
    head = RECHECK["qbittorrent"]["head"][:9]
    tags = [r for r in rows if r["problem"].startswith("broken rich-text")]
    ph = [r for r in rows if r not in tags]
    ph_by = defaultdict(list)
    for r in ph:
        ph_by[r["locale"]].append(r)
    title = (f"{len(ph)} translated strings in {len(ph_by)} languages show \"% 1\" or \"1%\" "
             "instead of names and numbers")
    picks = [example(rows, "th", "%1m"),
             example(rows, "gl", "External IPs: %1, %2"),
             example(rows, "fi", "'%1' was added."),
             example(rows, "ru", "There are %1 more results")]
    top = ", ".join(f"{l} {len(v)}" for l, v in sorted(ph_by.items(), key=lambda kv: -len(kv[1]))[:4])
    L = [
        "### qBittorrent & operating system versions", "",
        f"qBittorrent: 5.3.1 (the strings are unchanged on master at {head})",
        "Operating system: all (the strings are in the shipped translation files)",
        "Qt: checked with Qt 6.12.1 lrelease and QTranslator", "",
        "### What is the problem?", "",
        f"In the 5.3.1 translation files, {len(ph)} translated strings in {len(ph_by)} languages ({top}, …) have placeholders Qt can't fill, "
        "so users see `% 1`, `1%` or similar instead of the torrent name, path or number. "
        f"{len(tags)} more have a broken `<b>` or `<strong>` tag, so the rest of the text turns bold.", "",
        *table(picks), "",
        "I compiled each shipped `.ts` file with lrelease and looked the strings up through QTranslator, the way qBittorrent loads them. "
        "Translations come from Transifex, so these need fixing there by each language team; editing the `.ts` files here would be undone by the next sync.", "",
        "### Steps to reproduce", "",
        "1. Tools → Options → Behavior → Language: Thai, then restart qBittorrent.",
        '2. Download a torrent with less than an hour left.',
        '3. The ETA column shows "% 1 นาที" instead of the minutes left (`misc.cpp`, `"%1m"`).',
        '4. With Language: Finnish and "torrent added" notifications on, adding a torrent shows `\"% 1\" lisättiin.` instead of its name.', "",
        "### Additional context", "",
        *details(by, "release-5.3.1"), "",
        CREDIT, "",
        "### Log(s) & preferences file(s)", "",
        "n/a (the strings are in the shipped translation files)",
    ]
    return "qbittorrent", title, L


for target, title, L in (keepassxc(), qbittorrent()):
    body = "\n".join(L) + "\n"
    (ROOT / "reports" / f"{target}.issue.md").write_text(body)
    (ROOT / "reports" / f"{target}.title.txt").write_text(title + "\n")
    print(target, "|", title, "|", len(body), "chars")
