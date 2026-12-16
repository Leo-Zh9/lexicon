<!-- draft for lxqt/lxqt-runner, template: bug_report.md; fix path: LXQt Weblate -->
<!-- AI policy: none -->
**Title:** 1 translations in 2.5.0 show placeholders Qt can't fill (1 languages)

### Describe the bug

In the translation files shipped with 2.5.0, 1 translated strings in 1 languages don't show what the English shows: 1 also break rich-text tags.

### What users see

| language | English | translation as shown |
|---|---|---|
| ro_RO | <b>Note</b>: The size of top-level widgets are constrained to 2/3 of the desktop's height and width. | <b> Notă </ b> 2: Dimensiunea widget-urilor de nivel superior este limitată la 2/3 din înălțimea și lățimea de |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| ro_RO | 1 | [L63](https://github.com/lxqt/lxqt-runner/blob/ff81f87da5727253056e7835383773a609f8db46/translations/lxqt-runner_ro_RO.ts#L63) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 1 broken rich-text tags.

### How I checked

I compiled each shipped .ts file at 2.5.0 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 1 are still the same on `master` as of 765d398e.

### Fix

Translations come from LXQt's Weblate.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
