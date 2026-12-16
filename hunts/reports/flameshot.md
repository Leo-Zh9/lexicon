<!-- draft for flameshot-org/flameshot, template: bug-report.yaml; fix path: Hosted Weblate -->
<!-- AI policy: none -->
**Title:** 23 translations in v15.0.0 show placeholders Qt can't fill (6 languages)

### Describe the bug

In the translation files shipped with v15.0.0, 23 translated strings in 6 languages don't show what the English shows: 23 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value.

### What users see

| language | English | translation as shown |
|---|---|---|
| ta | Monitor «A»: «B» («C»x«D») | மானிட்டர்% 1:% 2 («A»x«B») |
| el | Unrecognized setting: '«A»'  | Μη αναγνωρισμένη ρύθμιση: '% 1'  |
| pt_BR | Scaling screenshot to: «A» «B» | Dimensionando a captura de tela para: % 1 % 2 |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| ta | 12 | [L132](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_ta.ts#L132), [L492](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_ta.ts#L492), [L499](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_ta.ts#L499), [L506](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_ta.ts#L506), [L513](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_ta.ts#L513) … |
| el | 6 | [L513](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_el.ts#L513), [L527](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_el.ts#L527), [L534](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_el.ts#L534), [L3057](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_el.ts#L3057), [L3203](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_el.ts#L3203) … |
| pt_BR | 2 | [L2547](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_pt_BR.ts#L2547), [L3058](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_pt_BR.ts#L3058) |
| bg | 1 | [L2447](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_bg.ts#L2447) |
| eu | 1 | [L3054](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_eu.ts#L3054) |
| ga | 1 | [L519](https://github.com/flameshot-org/flameshot/blob/f4f2e4e879f0e9b4cb7efb59f6b3f44ed05b1843/data/translations/Internationalization_ga.ts#L519) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 23 placeholder missing or mistyped.

### How I checked

I compiled each shipped .ts file at v15.0.0 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 23 are still the same on `master` as of 974770a7.

### Fix

Translations come from Hosted Weblate. Weblate's Qt format check (the `qt-format` flag on the component) flags this kind of mismatch for translators.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
