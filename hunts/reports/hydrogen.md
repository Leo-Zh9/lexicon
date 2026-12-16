<!-- draft for hydrogen-music/hydrogen, template: bug_report.md; fix path: repository -->
<!-- AI policy: none -->
**Title:** 3 translations in 1.2.7 show placeholders Qt can't fill (3 languages)

### Describe the bug

In the translation files shipped with 1.2.7, 3 translated strings in 3 languages don't show what the English shows: 3 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value.

### What users see

| language | English | translation as shown |
|---|---|---|
| el_GR | The file «A» exists.  Overwrite the existing file? | Το αρχείο % υπάρχει. Να επανωγραφεί; |
| pt-BR | Samplerate: «A» | Taxa de amostragem: 1% |
| zh_CN | Could not write to temporary directory «A». | 无法写入到临时目录 ％1 。 |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| el_GR | 1 | [L1035](https://github.com/hydrogen-music/hydrogen/blob/712c25f5bd42942edcb927cd3668f21991efbee2/data/i18n/hydrogen_el.ts#L1035) |
| pt-BR | 1 | [L186](https://github.com/hydrogen-music/hydrogen/blob/712c25f5bd42942edcb927cd3668f21991efbee2/data/i18n/hydrogen_pt_BR.ts#L186) |
| zh_CN | 1 | [L2321](https://github.com/hydrogen-music/hydrogen/blob/712c25f5bd42942edcb927cd3668f21991efbee2/data/i18n/hydrogen_zh_CN.ts#L2321) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 3 placeholder missing or mistyped.

### How I checked

I compiled each shipped .ts file at 1.2.7 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 3 are still the same on `main` as of 3c7f4456.

### Fix

The translation files live in this repository; the fixes are mechanical.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
