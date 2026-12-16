<!-- draft for texstudio-org/texstudio, template: bug.md; fix path: repository -->
<!-- AI policy: none -->
**Title:** 13 translations in 4.9.10 show placeholders Qt can't fill (8 languages)

### Describe the bug

In the translation files shipped with 4.9.10, 13 translated strings in 8 languages don't show what the English shows: 9 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 2 have a placeholder the code never fills, so users see `%1` or `%n` as text; 1 also break rich-text tags; 1 are plural forms that leave out or mistype the count.

### What users see

| language | English | translation as shown |
|---|---|---|
| pl | Values between 0 and «A» | Wartości pomiędzy 0% - 1% |
| br | The specified stdout redirection is not supported: "«A»". Please see the manual for details. | An adhenchañ stdout spisaet na vez ket kemeret e kont: '% 1'. Sellit ouzh an dornlevr mar plij evit gouzout hi |
| es | Values between 0 and «A» | Valores entre el 0 y 1% |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| pl | 3 | [L71](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_pl.ts#L71), [L13363](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_pl.ts#L13363), [L13370](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_pl.ts#L13370) |
| br | 2 | [L7180](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_br.ts#L7180), [L7185](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_br.ts#L7185) |
| es | 2 | [L71](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_es.ts#L71), [L747](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_es.ts#L747) |
| ug | 2 | [L3151](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_ug.ts#L3151), [L5750](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_ug.ts#L5750) |
| ca | 1 | [L744](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_ca.ts#L744) |
| si | 1 | [L13809](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_si.ts#L13809) |
| tr_TR | 1 | [L14171](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_tr_TR.ts#L14171) |
| zh_CN | 1 | [L12703](https://github.com/texstudio-org/texstudio/blob/429bdae2e446c5cca42fcee3454965446a62c52c/translation/texstudio_zh_CN.ts#L12703) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 9 placeholder missing or mistyped; 2 placeholder the code never fills; 1 broken rich-text tags; 1 plural form without the count.

### How I checked

I compiled each shipped .ts file at 4.9.10 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 13 are still the same on `master` as of 1c3cd524.

### Fix

The translation files are updated in this repository.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
