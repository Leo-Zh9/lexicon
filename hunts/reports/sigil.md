<!-- draft for Sigil-Ebook/Sigil, template: bug_report.yml; fix path: Transifex -->
<!-- AI policy: none -->
**Title:** 3 translations in 2.8.6 show placeholders Qt can't fill (3 languages)

### Describe the bug

In the translation files shipped with 2.8.6, 3 translated strings in 3 languages don't show what the English shows: 2 have a placeholder the code never fills, so users see `%1` or `%n` as text; 1 also break rich-text tags.

### What users see

| language | English | translation as shown |
|---|---|---|
| cs | Are you sure you want to restructure this epub? This action cannot be reversed. | Jste si jistý, že chcete změnit stavbu tohoto EPUB "%1"? Tento krok nelze vrátit zpět. |
| de | <p>The operation you requested cannot be performed because <b>«A»</b> is not a well-formed XML document.</p><p | <p>Der gewünschte Vorgang kann nicht ausgeführt werden, weil <b>«A»</b> kein ordnungsgemäß formatiertes XML-Do |
| fi | CSS entries added: 0 | CSS-ohjeita lisätty: %1 (n = 0) |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| cs | 1 | [L12702](https://github.com/Sigil-Ebook/Sigil/blob/6b0187a5f85664253e46b20f5bb0319e18f5e66f/src/Resource_Files/ts/sigil_cs.ts#L12702) |
| de | 1 | [L21904](https://github.com/Sigil-Ebook/Sigil/blob/6b0187a5f85664253e46b20f5bb0319e18f5e66f/src/Resource_Files/ts/sigil_de.ts#L21904) |
| fi | 1 | [L2685](https://github.com/Sigil-Ebook/Sigil/blob/6b0187a5f85664253e46b20f5bb0319e18f5e66f/src/Resource_Files/ts/sigil_fi.ts#L2685) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 2 placeholder the code never fills; 1 broken rich-text tags.

### How I checked

I compiled each shipped .ts file at 2.8.6 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 3 are still the same on `master` as of 5e198790.

### Fix

Translations come from Transifex, so they need fixing there.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
