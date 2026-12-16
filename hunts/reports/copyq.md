<!-- draft for hluk/CopyQ, template: bug_report.md; fix path: Hosted Weblate -->
<!-- AI policy: none -->
**Title:** 7 translations in v17.0.0 show placeholders Qt can't fill (7 languages)

### Describe the bug

In the translation files shipped with v17.0.0, 7 translated strings in 7 languages don't show what the English shows: 5 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 2 have a placeholder the code never fills, so users see `%1` or `%n` as text.

### What users see

| language | English | translation as shown |
|---|---|---|
| da_DK | Character «A» can be used to pass standard output to the next program. | Tegnet 1% kan anvendes til at videregive standard uddata til det næste program. |
| fa_IR | Error: «A» | خطا:٪ 1 |
| fr_FR | Not all items in the tab <strong>«A»</strong> were loaded successfully. Do you still want to load the tab and  | Tous les éléments de l'onglet <strong>% 1 </strong> n'ont pas été chargés avec succès. Voulez-vous toujours ch |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| da_DK | 1 | [L538](https://github.com/hluk/CopyQ/blob/d0c179f75c04974bfe801289ea6e58a1a49535fc/translations/copyq_da.ts#L538) |
| fa_IR | 1 | [L109](https://github.com/hluk/CopyQ/blob/d0c179f75c04974bfe801289ea6e58a1a49535fc/translations/copyq_fa.ts#L109) |
| fr_FR | 1 | [L2124](https://github.com/hluk/CopyQ/blob/d0c179f75c04974bfe801289ea6e58a1a49535fc/translations/copyq_fr.ts#L2124) |
| he_IL | 1 | [L3599](https://github.com/hluk/CopyQ/blob/d0c179f75c04974bfe801289ea6e58a1a49535fc/translations/copyq_he.ts#L3599) |
| ja_JP | 1 | [L1303](https://github.com/hluk/CopyQ/blob/d0c179f75c04974bfe801289ea6e58a1a49535fc/translations/copyq_ja.ts#L1303) |
| nl_NL | 1 | [L2374](https://github.com/hluk/CopyQ/blob/d0c179f75c04974bfe801289ea6e58a1a49535fc/translations/copyq_nl.ts#L2374) |
| pt_BR | 1 | [L334](https://github.com/hluk/CopyQ/blob/d0c179f75c04974bfe801289ea6e58a1a49535fc/translations/copyq_pt_BR.ts#L334) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 5 placeholder missing or mistyped; 2 placeholder the code never fills.

### How I checked

I compiled each shipped .ts file at v17.0.0 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 7 are still the same on `master` as of ea744668.

### Fix

Translations come from Hosted Weblate, whose Qt format check flags these for translators.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
