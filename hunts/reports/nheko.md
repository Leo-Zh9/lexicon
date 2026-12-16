<!-- draft for Nheko-Reborn/nheko, template: bug_report.yaml; fix path: Weblate (weblate.nheko.im) -->
<!-- AI policy: none -->
**Title:** 15 translations in v0.12.1 show placeholders Qt can't fill (11 languages)

### Describe the bug

In the translation files shipped with v0.12.1, 15 translated strings in 11 languages don't show what the English shows: 10 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 3 have a placeholder the code never fills, so users see `%1` or `%n` as text; 2 are plural forms that leave out or mistype the count.

### What users see

| language | English | translation as shown |
|---|---|---|
| ml | Unknown microphone: «A» | അജ്ഞാത മൈക്രോഫോൺ:% 1 |
| id | Event expiration for «A» | Kedaluwarsa peristiwa untuk |
| pt_BR | Because of the following reason Nheko wants to drop you to the login page: «A» If you think this is a mistake, | Devido ao seguinte motivo, Nheko deseja redirecioná-lo para a página de login: % 1 Se você acha que isso é um  |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| ml | 3 | [L198](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_ml.ts#L198), [L203](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_ml.ts#L203), [L239](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_ml.ts#L239) |
| id | 2 | [L1180](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_id.ts#L1180), [L4423](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_id.ts#L4423) |
| pt_BR | 2 | [L259](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_pt_BR.ts#L259), [L288](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_pt_BR.ts#L288) |
| de_DE | 1 | [L3990](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_de.ts#L3990) |
| et | 1 | [L3165](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_et.ts#L3165) |
| fi | 1 | [L4095](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_fi.ts#L4095) |
| nl_NL | 1 | [L3166](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_nl.ts#L3166) |
| pl | 1 | [L4259](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_pl.ts#L4259) |
| pt_PT | 1 | [L245](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_pt_PT.ts#L245) |
| uk | 1 | [L4597](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_uk.ts#L4597) |
| zh_CN | 1 | [L4575](https://github.com/Nheko-Reborn/nheko/blob/dc910109ad1e8704f61f6cd923cbe8272b6c7fef/resources/langs/nheko_zh_CN.ts#L4575) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 10 placeholder missing or mistyped; 3 placeholder the code never fills; 2 plural form without the count.

### How I checked

I compiled each shipped .ts file at v0.12.1 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 15 are still the same on `master` as of b15dcd13.

### Fix

Translations come from Nheko's Weblate, whose Qt format check flags these for translators.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
