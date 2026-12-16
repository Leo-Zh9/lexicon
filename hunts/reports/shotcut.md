<!-- draft for mltframework/shotcut, template: bug_report.md; fix path: Transifex -->
**Title:** 77 translations in v26.11.15 show placeholders Qt can't fill (18 languages)

### Describe the bug

In the translation files shipped with v26.11.15, 77 translated strings in 18 languages don't show what the English shows: 70 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 5 have a placeholder the code never fills, so users see `%1` or `%n` as text; 2 also break rich-text tags.

### What users see

| language | English | translation as shown |
|---|---|---|
| he_IL | Shortcut «A» is used by «B» | קיצור הדרך % 1 נמצא בשימוש על ידי «A» |
| ga | Ch: «A»: «B» («C» dBFS) | Ch: «A»:% 2 («B» dBFS) |
| hu_HU | Add High Pass filter at «A» Hz to remove rumble, mic bumps, and wind noise | Adjunk hozzá egy 1 Hz-es felsőáteresztő szűrőt a zúgás, a mikrofon-ütések és a szélzúgás eltávolításához |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| he_IL | 23 | [L47](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_he_IL.ts#L47), [L52](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_he_IL.ts#L52), [L1296](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_he_IL.ts#L1296), [L1389](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_he_IL.ts#L1389), [L4485](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_he_IL.ts#L4485) … |
| ga | 13 | [L793](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ga.ts#L793), [L7456](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ga.ts#L7456), [L9052](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ga.ts#L9052), [L9082](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ga.ts#L9082), [L9414](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ga.ts#L9414) … |
| hu_HU | 8 | [L526](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_hu.ts#L526), [L589](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_hu.ts#L589), [L604](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_hu.ts#L604), [L614](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_hu.ts#L614), [L9459](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_hu.ts#L9459) … |
| fr | 6 | [L614](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_fr.ts#L614), [L6552](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_fr.ts#L6552), [L9535](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_fr.ts#L9535), [L9540](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_fr.ts#L9540), [L9545](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_fr.ts#L9545) … |
| ar | 4 | [L9000](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ar.ts#L9000), [L9357](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ar.ts#L9357), [L13212](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ar.ts#L13212), [L13217](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ar.ts#L13217) |
| de | 4 | [L3480](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_de.ts#L3480), [L9661](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_de.ts#L9661), [L9669](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_de.ts#L9669), [L9677](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_de.ts#L9677) |
| gl | 4 | [L4485](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_gl.ts#L4485), [L10934](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_gl.ts#L10934), [L12424](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_gl.ts#L12424), [L20338](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_gl.ts#L20338) |
| fr_CA | 3 | [L328](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_fr_CA.ts#L328), [L9548](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_fr_CA.ts#L9548), [L9553](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_fr_CA.ts#L9553) |
| ro | 2 | [L1511](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ro.ts#L1511), [L2751](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ro.ts#L2751) |
| ru | 2 | [L14111](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ru.ts#L14111), [L22363](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_ru.ts#L22363) |
| cs_CZ | 1 | [L8742](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_cs.ts#L8742) |
| el_GR | 1 | [L9463](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_el.ts#L9463) |
| eu | 1 | [L7289](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_eu.ts#L7289) |
| it_IT | 1 | [L2760](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_it.ts#L2760) |
| th | 1 | [L3530](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_th.ts#L3530) |
| tr_TR | 1 | [L8243](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_tr.ts#L8243) |
| zh-Hans | 1 | [L1390](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_zh-Hans.ts#L1390) |
| zh_TW | 1 | [L12680](https://github.com/mltframework/shotcut/blob/a95318e778bb1552118c0e7087012b24cae7bddc/translations/shotcut_zh_TW.ts#L12680) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 70 placeholder missing or mistyped; 5 placeholder the code never fills; 2 broken rich-text tags.

### How I checked

I compiled each shipped .ts file at v26.11.15 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 77 are still the same on `master` as of 93296914.

### Fix

Translations come from Transifex, so they need fixing there.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
