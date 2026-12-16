<!-- draft for lxqt/pcmanfm-qt, template: bug_report.md; fix path: LXQt Weblate -->
<!-- AI policy: none -->
**Title:** 7 translations in 2.5.0 show placeholders Qt can't fill (3 languages)

### Describe the bug

In the translation files shipped with 2.5.0, 7 translated strings in 3 languages don't show what the English shows: 5 are plural forms that leave out or mistype the count; 2 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value.

### What users see

| language | English | translation as shown |
|---|---|---|
| he | Trash (3 items) | אשפה (שני פריטים) (n = 3) |
| et | Trash (3 items) | Prügikast (% Ln objekti) (n = 3) |
| hu | Do you want to open these «A» files? | Biztosan meg szeretné nyitni ezt a fájlt? (n = 0) |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| he | 5 | [L1768](https://github.com/lxqt/pcmanfm-qt/blob/f4be744f07d929228fcdcf0232fd3bf4d2879910/pcmanfm/translations/pcmanfm-qt_he.ts#L1768), [L1995](https://github.com/lxqt/pcmanfm-qt/blob/f4be744f07d929228fcdcf0232fd3bf4d2879910/pcmanfm/translations/pcmanfm-qt_he.ts#L1995), [L2003](https://github.com/lxqt/pcmanfm-qt/blob/f4be744f07d929228fcdcf0232fd3bf4d2879910/pcmanfm/translations/pcmanfm-qt_he.ts#L2003), [L2018](https://github.com/lxqt/pcmanfm-qt/blob/f4be744f07d929228fcdcf0232fd3bf4d2879910/pcmanfm/translations/pcmanfm-qt_he.ts#L2018), [L2034](https://github.com/lxqt/pcmanfm-qt/blob/f4be744f07d929228fcdcf0232fd3bf4d2879910/pcmanfm/translations/pcmanfm-qt_he.ts#L2034) |
| et | 1 | [L1768](https://github.com/lxqt/pcmanfm-qt/blob/f4be744f07d929228fcdcf0232fd3bf4d2879910/pcmanfm/translations/pcmanfm-qt_et.ts#L1768) |
| hu | 1 | [L2021](https://github.com/lxqt/pcmanfm-qt/blob/f4be744f07d929228fcdcf0232fd3bf4d2879910/pcmanfm/translations/pcmanfm-qt_hu.ts#L2021) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 5 plural form without the count; 2 placeholder missing or mistyped.

### How I checked

I compiled each shipped .ts file at 2.5.0 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 7 are still the same on `master` as of 89f3890d.

### Fix

Translations come from LXQt's Weblate, so they need fixing there.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
