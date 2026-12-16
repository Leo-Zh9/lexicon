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


def details(by, tag, prefix):
    """Line numbers per language, collapsed; one entry per file, no links."""
    out = [f"<details><summary>All affected strings by language (line numbers in the translation files at {tag})</summary>", ""]
    for l in sorted(by, key=lambda l: (-len(by[l]), l)):
        rs = sorted(by[l], key=lambda r: int(r["line"]))
        files = sorted({r["file"].rsplit("/", 1)[-1] for r in rs})
        out += [f"**{l}** ({len(rs)}, {', '.join(f'`{f}`' for f in files)}): " + ", ".join(r["line"] for r in rs), ""]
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
        f"Two problems in the 2.8.0 translations, both still on `develop`:", "",
        f"1. **Khmer: {len(km)} translated plural messages show in English.** Qt's plural rules (`numerus.cpp` in qttools) give Khmer two forms, like English. "
        "Transifex follows CLDR, which gives Khmer one, so `keepassxc_km.ts` has one `<numerusform>` per message and Qt ignores the translation at every count. "
        "The Khmer team can't fix this on Transifex, since it only offers one form. Khmer doesn't inflect for number, so copying the form into a second one when the files are pulled would fix them.",
        f"2. **{len(rest)} strings in {len(rest_by)} languages show a placeholder as typed, or drop the value** ({top}, …). "
        "Qt only fills `%` followed by a number (or `%n` in plurals), so `% 1`, `1%`, `$1` and the Arabic `٪n` stay on screen as typed. These need fixing on Transifex.", "",
        *table(picks), "",
        "Every string listed is still used by the 2.8.0 code, and every language here is in the language list.", "",
        "### Steps to Reproduce", "",
        "1. Settings → General → Basic Settings → Language: Khmer, then restart KeePassXC.",
        '2. Open any database. The status bar at the bottom right reads "4 Entry(s)" in English, though `keepassxc_km.ts` translates it (line 6149).',
        '3. Select an entry with TOTP and open Entries → TOTP → Show TOTP (Ctrl+Shift+T). The title and Copy button are Khmer, but the countdown reads "Expires in 30 second(s)" in English (line 10433).',
        '4. With Language: Slovak, the same TOTP dialog reads "Uplynie v **% n** sekunda (s)" instead of the seconds left.', "",
        "Reproduced in the official 2.8.0 AppImage (aarch64) on Linux; the translation files are the same on every platform. Screenshots: status bar and TOTP dialog in Khmer, TOTP dialog in Slovak.", "",
        "### Expected Versus Actual Behavior", "",
        "Expected: the translated text with the number or name filled in. Actual: English (Khmer), or the placeholder as typed (the other languages).", "",
        "### KeePassXC Debug Information", "",
        "```text", f"KeePassXC 2.8.0; the strings are unchanged on develop at {head}.", "Checked by compiling the shipped .ts files with lrelease and looking them up with QTranslator (Qt 6.12.1).", "```", "",
        "### Operating System", "", "All (the strings are in the shipped translation files)", "",
        *details(by, "2.8.0", "keepassxc_"), "",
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
        "Qt only fills `%` followed by a number, so `% 1` and `1%` stay on screen as typed. Every string listed is still used by the 5.3.1 code, and every language here is bundled and in the language list. "
        "I compiled each shipped `.ts` file with lrelease and looked the strings up through QTranslator, the way qBittorrent loads them. "
        "Translations come from Transifex, so these need fixing there by each language team; editing the `.ts` files here would be undone by the next sync.", "",
        "### Steps to reproduce", "",
        "1. Tools → Options → Behavior → Language: Thai, then restart qBittorrent.",
        '2. Download a torrent with between 1 and 60 minutes left.',
        '3. The ETA column shows "% 1 นาที" instead of the minutes left (`misc.cpp`, `"%1m"`).',
        '4. With Language: Finnish and Tools → Options → Advanced → "Display notifications for added torrents" on, adding a torrent shows the notification `\"% 1\" lisättiin.` instead of its name.', "",
        "Reproduced in the official 5.3.1 AppImage (x86_64) on Linux. Screenshots: the ETA column in Thai, the notification in Finnish.", "",
        "### Additional context", "",
        *details(by, "release-5.3.1", "qbittorrent_"), "",
        CREDIT, "",
        "### Log(s) & preferences file(s)", "",
        "n/a (the strings are in the shipped translation files)",
    ]
    return "qbittorrent", title, L


def mixxx():
    rows, by = load("mixxx")
    head = RECHECK["mixxx"]["head"][:9]
    kinds = defaultdict(int)
    for r in rows:
        kinds[r["problem"]] += 1
    top = ", ".join(f"{l} {len(v)}" for l, v in sorted(by.items(), key=lambda kv: -len(kv[1]))[:5])
    title = f"{len(rows)} translated strings in {len(by)} languages show \"% 1\", \"1%\" or \"%n\" instead of deck numbers, names and counts"
    picks = [example(rows, "da", "Deck %1"), example(rows, "fa", "Album"), example(rows, "he", "Microphone %1"),
             example(rows, "ru", "Setting color of %n track(s)"), example(rows, "it", "Jump forward by 1 beat.")]
    L = [
        "### Bug Description", "",
        f"In the 2.5.6 translations, {len(rows)} strings in {len(by)} languages ({top}, …) show a placeholder as typed or lose the number:", "",
        f"- {kinds['placeholder missing or mistyped']} have `% 1`, `1%` or a hard-coded `1` where the code passes a value. Qt only fills `%` followed by a number, so these stay on screen as typed.",
        f"- {kinds['placeholder the code never fills']} add `%1` or `%n` to a string the code translates without a value, so the marker itself is shown (Persian library headers, Italian beat-jump tooltips).",
        f"- {kinds['plural form without the count']} plural forms drop the count. In Russian, every \"… of %n track(s)\" progress message says \"one track\" for 21, 31, … tracks.", "",
        *table(picks), "",
        "Steps to reproduce:", "",
        "1. Preferences → Interface → Locale: Danish, then restart Mixxx.",
        "2. Right-click one track in the library and open Load to → Deck: every deck entry reads \"Pladespiller 1\".",
        "3. With Locale: Persian, the library's Album and Artist column headers read \"کل %n آلبوم\" and \"کل %n هنرمند\".", "",
        "Reproduced in 2.5.6 from the Mixxx PPA (Ubuntu 24.04, arm64). Screenshots: the Load to → Deck menu in Danish, the library headers in Persian.", "",
        "Every string listed is still used by the 2.5.6 code, every language here is in the Locale list, and the text matches the `.qm` files shipped in `res/translations`. "
        "I compiled the `.ts` files with lrelease and looked the strings up through QTranslator, the way Mixxx loads them. The translations come from Transifex, so they need fixing there.", "",
        *details(by, "2.5.6", "mixxx_"), "",
        CREDIT, "",
        "### Version", "", f"2.5.6 (the strings are unchanged on main at {head})", "",
        "### OS", "", "All (the strings are in the shipped translation files)",
    ]
    return "mixxx", title, L


def shotcut():
    rows, by = load("shotcut")
    head = RECHECK["shotcut"]["head"][:9]
    top = ", ".join(f"{l} {len(v)}" for l, v in sorted(by.items(), key=lambda kv: -len(kv[1]))[:5])
    title = f"{len(rows)} translated strings in {len(by)} languages show \"% 1\" or \"1%\" instead of names and numbers"
    picks = [example(rows, "he_IL", "Append playlist item"), example(rows, "fr", "Add marker: %1"),
             example(rows, "ga", "Track: %1, Clip: %2"), example(rows, "zh_TW", "Tone: %1Hz")]
    L = [
        "**OS and Version (please complete the following information):**",
        " - Operating System: Linux (Ubuntu 24.04); the strings are in the shipped translation files, so every platform is affected",
        f" - Shotcut Version: 26.11.15, official AppImage (the strings are unchanged on master at {head})", "",
        "**Describe the bug**", "",
        f"{len(rows)} translated strings in {len(by)} languages ({top}, …) have a placeholder Qt can't fill, so users see `% 1`, `1%` or similar instead of the clip, marker or number. "
        "Qt only fills `%` followed by a number, so these stay on screen as typed. Every string listed is still used by the 26.11.15 code, and every language here ships in the release.", "",
        *table(picks), "",
        "«A» stands for the value Shotcut fills in.", "",
        "**Steps To Reproduce**",
        "1. Settings → Language: Hebrew, restart Shotcut.",
        "2. Open any media file and click \"+\" under the playlist to append it.",
        "3. View → History: the entry reads \"הוסף פריט רשימת השמעה% 1\" (Append playlist item % 1).",
        "4. With Language: French, append a clip to the timeline and add a marker: History reads \"Ajout du marqueur: 1%\" instead of the marker's name.", "",
        "**Expected behavior**", "", "The item number or marker name in place of `% 1` and `1%`, as in English.", "",
        "**Screenshots**", "", "History panel in Hebrew and in French (attached).", "",
        "The translations come from Transifex, so they need fixing there.", "",
        *details(by, "26.11.15", "shotcut_"), "",
        CREDIT,
    ]
    return "shotcut", title, L


def tiled():
    rows, by = load("tiled")
    head = RECHECK["tiled"]["head"][:9]
    title = "Adding a second image layer hangs Tiled in Thai; Tamil undo texts show \"%N\""
    picks = [example(rows, "ta", "Duplicate %n Object(s)"), example(rows, "th", "Image Layer %1"),
             example(rows, "it", "Move %n Object(s) to Layer"), example(rows, "fi", "Unsupported map orientation")]
    L = [
        "### Describe the bug", "",
        "With the interface in Thai, adding a second image layer freezes Tiled. `MapDocument::newLayerName` loops on `tr(\"Image Layer %1\").arg(++number)` until the name is unused, "
        "but the Thai translation of \"Image Layer %1\" (`tiled_th.ts`, line 4786) has no `%1`. `arg()` then returns the same name every time and the loop never ends once one image layer exists. "
        "stderr fills with `QString::arg: Argument missing` (about 4 million lines in 15 seconds) and the window stops responding.", "",
        "A guard in the loop (stop when the candidate doesn't change, or fall back to the untranslated pattern) would keep a translation from hanging the app. The Thai string itself needs `%1` on Weblate.", "",
        f"The same check found {len(rows)} translated strings in {len(by)} languages with a placeholder Qt can't fill. Most are Tamil plural messages that write `%N`; Qt only replaces lowercase `%n`, so users see \"%N\" in undo texts such as \"Duplicate %n Object(s)\".", "",
        *table(picks), "",
        "### Steps to reproduce", "",
        "1. Edit → Preferences → Interface → Language: Thai, restart Tiled, open any map.",
        "2. Layer → New → Image Layer. The layer is named \"เลเยอร์รูปภาพ\" with no number.",
        "3. Layer → New → Image Layer again. Tiled stops responding.",
        "4. With Language: Tamil, select two objects and duplicate them (Ctrl+D). The Edit menu's undo item reads \"செயல்தவிர் %N பொருள்களை நகல்\".", "",
        "Screenshots: the frozen window in Thai and the Edit menu in Tamil (attached).", "",
        "### Expected behavior", "",
        "A second image layer is added (\"Image Layer 2\" in English), and undo texts show the number of objects.", "",
        "### OS version", "", "Linux (Ubuntu 24.04); the loop and the translation files are the same on every platform", "",
        "### Tiled version", "", f"1.12.2, official AppImage. The loop and the Thai string are unchanged on master at {head}.", "",
        *details(by, "1.12.2", "tiled_"), "",
        CREDIT,
    ]
    return "tiled", title, L


def flameshot():
    title = "AppImage never loads Flameshot's translations, so the interface stays in English"
    L = [
        "### Flameshot Version", "", "15.0.0 (official AppImage from the v15.0.0 release); the path code is unchanged on master (974770a71)", "",
        "### Installation Type", "", "AppImage", "",
        "### Operating System type and version", "", "Linux (Ubuntu 24.04 x86_64)", "",
        "### Description", "",
        "The AppImage never finds Flameshot's own `.qm` files, so the interface stays in English whatever language is set. With `uiLanguage=ta` it prints `\"No Flameshot translation found for ta\"` and the Capture Launcher is in English. The Debian 13 package from the same release, with the same setting, shows the launcher in Tamil.", "",
        "`PathInfo::translationsPaths()` searches `APP_PREFIX/share/flameshot/translations`, `<binary dir>/translations`, `/usr/share/flameshot/translations` and `/usr/local/share/flameshot/translations`. "
        "Linux-pack.yml builds the AppImage with `-DCMAKE_INSTALL_PREFIX=/usr`, so `APP_PREFIX` points at the host's `/usr`, while the AppImage's 43 `.qm` files sit at `usr/share/flameshot/translations` inside the image, next to `usr/bin`. "
        "Adding `<binary dir>/../share/flameshot/translations` to the list would cover it.", "",
        "### Steps to reproduce", "",
        "1. In `~/.config/flameshot/flameshot.ini` set `uiLanguage=ta`.",
        "2. Start the AppImage and run `flameshot launcher` (or open the launcher from the tray).",
        "3. The launcher is in English, and the terminal shows `No Flameshot translation found for ta`.",
        "4. Install `flameshot-15.0.0-1.debian-13.*.deb` from the same release with the same setting: the launcher is in Tamil.",
        "5. In the AppImage, Configuration → Interface → UI language offers only \"auto\", since the list is built from the same search paths, so there is no way to pick a language.", "",
        "### Screenshots or screen recordings", "", "The Capture Launcher from the AppImage and from the Debian package with the same setting, and the AppImage's UI language list (attached).", "",
        CREDIT,
    ]
    return "flameshot", title, L


FILED = {b["target"] for b in json.loads((ROOT.parent / "findings" / "bugs.json").read_text())}

for target, title, L in (keepassxc(), qbittorrent(), mixxx(), shotcut(), tiled(), flameshot()):
    body = "\n".join(L) + "\n"
    if target in FILED:
        # reports/<target>.issue.md holds the text as filed; never overwrite it.
        # <target>.edit.md is the proposed corrected text.
        (ROOT / "reports" / f"{target}.edit.md").write_text(f"{title}\n\n{body}")
        continue
    (ROOT / "reports" / f"{target}.issue.md").write_text(body)
    (ROOT / "reports" / f"{target}.title.txt").write_text(title + "\n")
    print(target, "|", title, "|", len(body), "chars")
