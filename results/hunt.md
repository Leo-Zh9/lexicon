# Bug hunt: translations shipped by open-source Qt apps

Method in `hunts/README.md`. Raw: `hunts/findings/`, `hunts/confirmed/`, `hunts/recheck.json`. Drafts: `hunts/reports/`. Nothing has been filed.

## Scanned

Eleven Qt applications, every `.ts` file in a tagged release, pinned to the tag's commit (`hunts/manifests/`).

| project | release | files | finished translations | validator errors | shown by Qt | still on default branch | reported strings | languages | fix path |
|---|---|---|---|---|---|---|---|---|---|
| QGIS | final-3_44_16 | 42 | 1,192,629 | 3,674 | 3,531 | 3,440 | 2,612 | 35 | Transifex |
| Nextcloud desktop client | v35.0.6 | 63 | 73,527 | 555 | 546 | 546 | 371 | 36 | Transifex |
| FreeCAD | 26.3 | 51 | 111,295 | 319 | 315 | 314 | 251 | 19 | Crowdin |
| KeePassXC | 2.8.0 | 47 | 103,142 | 164 | 160 | 160 | 103 | 20 | Transifex |
| MuseScore | v4.7.8 | 141 | 417,684 | 124 | 111 | 111 | 66 | 25 | Transifex |
| qBittorrent | release-5.3.1 | 60 | 124,872 | 114 | 107 | 86 | 73 | 25 | Transifex |
| Shotcut | v26.11.15 | 42 | 133,643 | 110 | 102 | 102 | 77 | 18 | Transifex |
| Mumble | v1.5.939 | 44 | 58,208 | 97 | 89 | 84 | 69 | 13 | Hosted Weblate |
| Flameshot | v15.0.0 | 49 | 16,842 | 34 | 34 | 34 | 25 | 6 | Hosted Weblate |
| qTox | v1.17.6 | 44 | 22,326 | 28 | 28 | 11 | 7 | 4 | Weblate |
| lxqt-panel | 2.5.1 | 59 | 3,692 | 5 | 1 | 1 | 1 | 1 | Weblate |
| **all** | | **642** | **2,257,860** | **5,224** | **5,024** | **4,889** | **3,655** | | |

- *Shown by Qt*: each file compiled with Qt 6.12.1's `lrelease`, the message looked up through `QTranslator` the way `tr()` does, `arg()` values filled; the finding counts when the result shows a raw marker (`%1`, `% 1`, `1%`, `٪1`, `$1`, `%n`), loses a value the English shows, loses the count, or falls back to the English text. Rich-text findings count when `QTextDocument`, the engine Qt labels use, lays the translation out with at least a quarter more of it in bold than the English, with no bold where the English has some, or with the link text mostly gone.
- *Still on default branch*: the same message has the same translation on the project's default branch today.
- *Reported strings*: distinct translated strings (a plural message failing in several forms counts once), after dropping 17 findings whose English source is empty (code never looks those up) and 6 plural messages that use `%n` where the source has `%1` for the same count (displays correctly).

What users get, per Qt:

| | |
|---|---|
| Nextcloud, Persian | "1% از 2% در استفاده" for "«A» of «B» in use" |
| QGIS, Tamil (most of its 2,612) | "கணிப்பு (% 1)" for "Projection («A»)" |
| Nextcloud, Irish (327 strings) | "Earráid agus eolaire % 1 á oscailt" for "Error while opening directory «A»" |
| KeePassXC, Khmer (41 plural messages) | the English text for every count: the file has one plural form where Qt's rule for Khmer has two, and Qt falls back to the source |
| KeePassXC, Arabic | "تم تسريب كلمة مرور لـ'«A»' ٪2 مرة!" for "Password for '«A»' has been leaked «B» time(s)!" |
| Mumble, Albanian | translations attached to the wrong messages, e.g. "Deny «A»" shown as "Mohoje" with the value gone |
| Shotcut, Hebrew | "קיצור הדרך % 1 שמור לשימוש על ידי % 2" |

## How much of it is real

- I read a random sample of 60 reported findings (6 per project for the first ten, seed 20261215): 59 real, 1 a message with an empty English source, a class now excluded. Eight more from QGIS, read after it was added: all real.
- Qt showed no problem for 57 findings, 42 of them rich-text tags that render close enough to the English (for example a missing `</strong>` at the very end of a string). Those are not reported.
- False positives found during the hunt, each fixed in the validator with a test before the numbers above were taken:
  - `uz@Latn` rejected as a locale (562 findings on qBittorrent);
  - Turkish `%100` for "100%" read as a placeholder (18 on Shotcut);
  - empty translations of empty sources (187 on FreeCAD);
  - plural translations that add `%n` where the English leaves the count out (14 on qTox).
- An earlier KeePassXC-only run labelled every finding by hand (`validation.md`): 97% real.

The projects' own checks miss these: a Nextcloud maintainer noted in #9558 that Transifex has warned their translators about broken placeholders for a few years, yet 371 strings in 36 languages still ship with them; Mumble and Flameshot run on Weblate, whose Qt format check is opt-in per component.

## Drafts

One draft per project in `hunts/reports/<project>.md`, with a CSV of every string and line to attach. Each follows the project's bug template and says where the fix belongs (the translation platform, not a PR against synced files). None is filed.
