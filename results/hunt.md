# Bug hunt: translations shipped by open-source Qt apps

Method in `hunts/README.md`. Raw: `hunts/findings/`, `hunts/confirmed/`, `hunts/recheck.json`, `hunts/live.json`. Drafts: `hunts/reports/`. Filed reports: the table in the README.

## Scanned

24 Qt applications and components, every `.ts` file in a tagged release, pinned to the tag's commit (`hunts/manifests/`). Targets were found with `hunts/discover.py`, which looks for locale-suffixed `.ts` folders in a repository's release tree.

<!-- table:start -->
| project | release | files | finished translations | validator errors | shown by Qt | still on default branch | reported strings | languages | fix path |
|---|---|---|---|---|---|---|---|---|---|
| QGIS | final-3_44_16 | 42 | 1,192,629 | 3,674 | 3,525 | 3,434 | 2,597 | 33 | Transifex |
| Nextcloud desktop client | v35.0.6 | 63 | 73,527 | 555 | 518 | 545 | 338 | 34 | Transifex |
| FreeCAD | 26.3 | 51 | 111,295 | 319 | 315 | 314 | 229 | 18 | Crowdin |
| KeePassXC | 2.8.0 | 47 | 103,142 | 164 | 159 | 159 | 102 | 19 | Transifex |
| Mixxx | 2.5.6 | 78 | 104,294 | 141 | 133 | 125 | 104 | 26 | Transifex |
| MuseScore | v4.7.8 | 141 | 417,684 | 124 | 111 | 111 | 59 | 23 | Transifex |
| qBittorrent | release-5.3.1 | 60 | 124,872 | 114 | 107 | 86 | 73 | 25 | Transifex |
| Shotcut | v26.11.15 | 42 | 133,643 | 109 | 99 | 100 | 74 | 16 | Transifex |
| Mumble | v1.5.939 | 44 | 58,208 | 97 | 88 | 83 | 68 | 13 | Hosted Weblate |
| PCSX2 | v2.8.2 | 44 | 137,068 | 73 | 38 | 38 | 34 | 15 | Crowdin |
| Tiled | v1.12.2 | 29 | 24,081 | 49 | 47 | 47 | 43 | 8 | Hosted Weblate |
| Flameshot | v15.0.0 | 49 | 16,842 | 34 | 34 | 34 | 23 | 6 | Hosted Weblate |
| Nheko | v0.12.1 | 33 | 14,238 | 34 | 20 | 18 | 15 | 11 | Weblate (weblate.nheko.im) |
| TeXstudio | 4.9.10 | 35 | 74,086 | 33 | 14 | 14 | 13 | 8 | repository |
| Mudlet | Mudlet-5.1.2 | 25 | 31,255 | 31 | 14 | 14 | 14 | 6 | Crowdin |
| qTox | v1.17.6 | 44 | 22,326 | 28 | 28 | 11 | 7 | 4 | Weblate |
| Sigil | 2.8.6 | 22 | 88,987 | 12 | 5 | 5 | 3 | 3 | Transifex |
| CopyQ | v17.0.0 | 34 | 17,186 | 9 | 7 | 7 | 7 | 7 | Hosted Weblate |
| PCManFM-Qt | 2.5.0 | 57 | 19,940 | 9 | 7 | 7 | 7 | 3 | LXQt Weblate |
| Hydrogen | 1.2.7 | 21 | 11,976 | 6 | 4 | 3 | 3 | 3 | repository |
| LXQt panel | 2.5.1 | 59 | 3,692 | 5 | 1 | 1 | 1 | 1 | LXQt Weblate |
| DuckStation | latest | 23 | 138,635 | 2 | 1 | 1 | 1 | 1 | repository |
| LXQt runner | 2.5.0 | 58 | 1,191 | 1 | 1 | 1 | 1 | 1 | LXQt Weblate |
| lxqt-config | 2.5.1 | 53 | 48 | 0 | 0 | 0 | 0 | 0 | Weblate |
| **all (24 projects)** | | **1,154** | **2,920,845** | **5,623** | **5,276** | **5,158** | **3,816** | | |
<!-- table:end -->

- *Shown by Qt*: each file compiled with Qt 6.12.1's `lrelease`, the message looked up through `QTranslator` the way `tr()` does, `arg()` values filled; the finding counts when the result shows a raw marker (`%1`, `% 1`, `1%`, `٪1`, `$1`, `%n`), loses a value the English shows, loses the count, or falls back to the English text. Rich-text findings count when `QTextDocument`, the engine Qt labels use, lays the translation out with at least a quarter more of it in bold than the English, or with the link text mostly gone. A translation that only lost its bold is recorded as minor and not reported.
- *Still on default branch*: the same message has the same translation on the project's default branch today.
- *Reported strings*: distinct translated strings (a plural message failing in several forms counts once), after dropping 17 findings whose English source is empty (code never looks those up) and 6 plural messages that use `%n` where the source has `%1` for the same count (displays correctly).

What users get, per Qt:

| | |
|---|---|
| Nextcloud, Persian | "1% از 2% در استفاده" for "«A» of «B» in use" |
| QGIS, Tamil (2,046 of its 2,597) | "கணிப்பு (% 1)" for "Projection («A»)" |
| Nextcloud, Irish (212 strings) | "Earráid agus eolaire % 1 á oscailt" for "Error while opening directory «A»" |
| KeePassXC, Khmer (41 plural messages) | the English text for every count: the file has one plural form where Qt's rule for Khmer has two, and Qt falls back to the source |
| KeePassXC, Arabic | "تم تسريب كلمة مرور لـ'«A»' ٪2 مرة!" for "Password for '«A»' has been leaked «B» time(s)!" |
| Mumble, Albanian | translations attached to the wrong messages, e.g. "Deny «A»" shown as "Mohoje" with the value gone |
| Shotcut, Hebrew | "קיצור הדרך % 1 שמור לשימוש על ידי % 2" |

Two more kinds of finding, not counted above because they are not about a single string:

- TeXstudio 4.9.10 ships `translation/qt_cs.ts` encoded as UTF-16 while it declares UTF-8; Qt's lrelease refuses it ("incorrectly encoded content"). The repository also ships a compiled `qt_cs.qm`, so users are probably not affected.
- PCManFM-Qt's Hebrew plural messages carry CLDR's forms (one, two, many, other) where Qt uses two, so Qt shows the "two" form for any count above one: "נבחרו שני פריטים" ("two items selected") for three. The same pattern explains French's 55 review items in KeePassXC.

## How much of it is real

- I read a random sample of 60 reported findings (6 per project for the first ten, seed 20261215): 59 real, 1 a message with an empty English source, a class now excluded. Eight more from QGIS, read after it was added: all real. 36 more from the 13 projects added last (3 each where there were findings): 31 real and 5 that only lost bold text, which led to counting lost bold as minor.
- Qt showed no problem for 347 findings (5,623 found, 5,276 shown), 258 of them rich-text tags that render close enough to the English (for example a missing `</strong>` at the very end of a string) or only lose bold. Those are not reported.
- False positives found during the hunt, each fixed in the validator with a test before the numbers above were taken:
  - `uz@Latn` rejected as a locale (562 findings on qBittorrent);
  - Turkish `%100` for "100%" read as a placeholder (18 on Shotcut);
  - empty translations of empty sources (187 on FreeCAD);
  - plural translations that add `%n` where the English leaves the count out (14 on qTox).
- An earlier KeePassXC-only run labelled every finding by hand (`validation.md`): 97% real.
- An independent check of the filed Nextcloud report found two more classes, now excluded everywhere:
  - translations whose message the released code no longer uses (5 of Nextcloud's 371; 42 dead and 13 undecided across all projects, found with `live.py`);
  - plural messages that fall back to English where the translation was English already (25 Lao and 2 Macedonian strings in Nextcloud), so users see no difference.
- QGIS was confirmed before the English-copy rule existed (its files were deleted to save disk), so its count may still include a few such strings.

The projects' own checks miss these: a Nextcloud maintainer noted in #9558 that Transifex has warned their translators about broken placeholders for a few years, yet 338 strings in 34 languages that the client still uses ship with them; Mumble and Flameshot run on Weblate, whose Qt format check is opt-in per component.

## Drafts

One draft per project in `hunts/reports/<project>.md`, with a CSV of every string and line to attach. Each follows the project's bug template and says where the fix belongs (the translation platform, not a PR against synced files). Nextcloud's, KeePassXC's and qBittorrent's have been filed; the rest are drafts.
