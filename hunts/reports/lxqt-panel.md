<!-- draft for lxqt/lxqt-panel, template: bug_report.md; fix path: LXQt Weblate -->
<!-- AI policy: none -->
**Title:** 1 translations in 2.5.1 show placeholders Qt can't fill (1 languages)

### Describe the bug

In the translation files shipped with 2.5.1, 1 translated strings in 1 languages don't show what the English shows: 1 have a placeholder the code never fills, so users see `%1` or `%n` as text.

### What users see

| language | English | translation as shown |
|---|---|---|
| pa | % | %1 |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| pa | 1 | [L82](https://github.com/lxqt/lxqt-panel/blob/d9b879dbd30a8617becee2dfd5e2fdee8d5b2b36/panel/translations/lxqt-panel_pa.ts#L82) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 1 placeholder the code never fills.

### How I checked

I compiled each shipped .ts file at 2.5.1 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 1 are still the same on `master` as of 71ae0a26.

### Fix

Translations come from LXQt's Weblate.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
