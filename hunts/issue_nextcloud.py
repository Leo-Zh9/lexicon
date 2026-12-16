"""Builds the Nextcloud desktop issue (title and body in the project's bug
form) from hunts/reports/nextcloud-desktop.csv.

Filed as nextcloud/desktop#11715 and edited there after an independent
audit; reports/nextcloud-desktop.issue.md is the text as filed. This script
writes the original draft to nextcloud-desktop.draft.md so it never
overwrites that record."""

import csv
import json
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parent
rows = list(csv.DictReader(open(ROOT / "reports" / "nextcloud-desktop.csv")))
head = json.loads((ROOT / "recheck.json").read_text())["nextcloud-desktop"]["head"]
by = defaultdict(list)
for r in rows:
    by[r["locale"]].append(r)
locs = sorted(by, key=lambda l: (-len(by[l]), l))


def find(l, en):
    return next(r for r in by[l] if en is None or r["english"] == en)


examples = [("ga", "In %1"), ("fa", "%1 in use"), ("bg_BG", None), ("lo", "%1 second(s) ago")]
title = f'Translated strings show "% 1" or "1%" instead of file names and numbers in {len(by)} languages'
L = [
    "### ⚠️ Before submitting, please verify the following: ⚠️", "",
    "- [x] This is a **bug**, not a question or a configuration issue.",
    "- [x] This issue is **not** already reported on Github (I have searched for it).",
    "- [x] Nextcloud Server and Desktop Client are **up to date**. See [Server Maintenance and Release Schedule](https://github.com/nextcloud/server/wiki/Maintenance-and-Release-Schedule) and [Desktop Releases](https://nextcloud.com/install/#install-clients) for supported versions.",
    "- [x] I agree to follow Nextcloud's [Code of Conduct](https://nextcloud.com/contribute/code-of-conduct/)", "",
    "### Bug description", "",
    f"In the 35.0.6 translation files, {len(rows)} translated strings in {len(by)} languages have placeholders that Qt can't fill, so users see `% 1`, `1%` or similar instead of the file name, account or number. "
    f"It's the same problem as #9558 (Chinese), in other languages. Most are Irish ({len(by['ga'])}), Persian ({len(by['fa'])}) and Lao ({len(by['lo'])}); in Lao, plural messages have one form where Qt expects two, so Qt shows the English text.", "",
    "| language | English | what is shown |", "|---|---|---|",
]
for l, en in examples:
    r = find(l, en)
    L.append(f"| {l} | {r['english'][:80]} | {r['what Qt shows'][:80]} |")
L += ["", "«A» is the value the client passes in.", "",
      "### Steps to reproduce", "",
      "1. Set the desktop client's language to Irish (Gaeilge).",
      "2. Open the main window and hover an entry in the activity list.",
      '3. The location tooltip (`qsTr("In %1")` in `ActivityItem.qml`) reads "I % 1" instead of the folder. Screen readers get "Oscail % 1 go háitiúil" for "Open %1 locally" on the same item.', "",
      "### Expected behavior", "", "The folder, file name or number in place of `% 1`, as in English.", "",
      "### Which files are affected by this bug", "", f"`translations/client_*.ts`, {len(by)} languages (full list below)", "",
      "### Operating system", "", "All (the strings are in the shipped translation files)", "",
      "### Which version of the operating system you are running.", "", "n/a", "",
      "### Installation method", "", "n/a", "",
      "### Nextcloud Server version", "", "n/a (client strings)", "",
      "### Nextcloud Desktop Client version", "", f"35.0.6; unchanged on `master` at {head[:9]}", "",
      "### Did this occur after an update or on a clean installation?", "", "n/a", "",
      "### Are you using the Nextcloud Server Encryption module?", "", "n/a", "",
      "### Additional info", "",
      "I compiled each shipped `.ts` file with Qt's lrelease and looked these strings up through QTranslator, the way the client does; each one shows the placeholder as text, drops the value, or falls back to English. The translations come from Transifex, so they need fixing there.", "",
      "<details><summary>All affected strings by language (links to the line in 35.0.6)</summary>", ""]
for l in locs:
    rs = sorted(by[l], key=lambda r: int(r["line"]))
    L += [f"**{l}** ({len(rs)}): " + ", ".join(f"[L{r['line']}]({r['link']})" for r in rs), ""]
L += ["</details>", "", "Found while bug hunting translation files with lexicon, a tool I built."]
(ROOT / "reports" / "nextcloud-desktop.draft.md").write_text("\n".join(L) + "\n")
print(title, len("\n".join(L)), "chars")
