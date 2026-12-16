<!-- draft for stenzek/duckstation, template: (none); fix path: repository -->
<!-- AI policy: forbidden -->
**Title:** 1 translations in latest show placeholders Qt can't fill (1 languages)

### Describe the bug

In the translation files shipped with latest, 1 translated strings in 1 languages don't show what the English shows: 1 have an empty form.

### What users see

| language | English | translation as shown |
|---|---|---|
| es_419 | 0 replacement textures found. | 0 replacement textures found. (n = 0) |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| es_419 | 1 | [L17103](https://github.com/stenzek/duckstation/blob/ada62605141b8847e8d85d90ff978ba9c5228a1d/src/duckstation-qt/translations/duckstation-qt_es.ts#L17103) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 1 empty form.

### How I checked

I compiled each shipped .ts file at latest with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 1 are still the same on `master` as of 4e65f1d5.

### Fix

Translations are updated through pull requests to this repository.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
