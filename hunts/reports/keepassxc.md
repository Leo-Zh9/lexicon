<!-- draft for keepassxreboot/keepassxc, template: bug_report.yml; fix path: Transifex -->
**Title:** 103 translations in 2.8.0 show placeholders Qt can't fill (20 languages)

### Describe the bug

In the translation files shipped with 2.8.0, 103 translated strings in 20 languages don't show what the English shows: 45 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 41 are plural messages with fewer forms than Qt uses for the language, so Qt shows the English text instead; 13 are plural forms that leave out or mistype the count; 3 have a placeholder the code never fills, so users see `%1` or `%n` as text; 1 also break rich-text tags.

### What users see

| language | English | translation as shown |
|---|---|---|
| km | Access error for config file «A» | កំហុសពេលចូលប្រើ ដោយសារឯកសារប្រមូលបាន ១%  |
| ar | [0 more message(s) skipped] | [تم تخطي المزيد من الرسائل ٪n] (n = 0) |
| th | Very long delay detected, max is «A»: «B» | ตรวจพบความล่าช้า มากสุด 1%: 2% |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| km | 43 | [L195](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_km.ts#L195), [L1064](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_km.ts#L1064), [L1576](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_km.ts#L1576), [L1604](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_km.ts#L1604), [L1609](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_km.ts#L1609) … |
| ar | 17 | [L1575](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_ar.ts#L1575), [L1604](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_ar.ts#L1604), [L1994](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_ar.ts#L1994), [L2012](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_ar.ts#L2012), [L2517](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_ar.ts#L2517) … |
| th | 10 | [L804](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_th.ts#L804), [L812](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_th.ts#L812), [L3945](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_th.ts#L3945), [L4182](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_th.ts#L4182), [L5602](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_th.ts#L5602) … |
| sl | 5 | [L2252](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_sl.ts#L2252), [L3472](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_sl.ts#L3472), [L6611](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_sl.ts#L6611), [L8387](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_sl.ts#L8387), [L8457](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_sl.ts#L8457) |
| fi | 4 | [L2518](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_fi.ts#L2518), [L2616](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_fi.ts#L2616), [L4692](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_fi.ts#L4692), [L8825](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_fi.ts#L8825) |
| es | 3 | [L1154](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_es.ts#L1154), [L1937](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_es.ts#L1937), [L8263](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_es.ts#L8263) |
| hu | 3 | [L988](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_hu.ts#L988), [L2710](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_hu.ts#L2710), [L8034](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_hu.ts#L8034) |
| lt | 3 | [L4040](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_lt.ts#L4040), [L8856](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_lt.ts#L8856), [L10347](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_lt.ts#L10347) |
| my | 3 | [L7779](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_my.ts#L7779), [L7803](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_my.ts#L7803), [L7811](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_my.ts#L7811) |
| sk | 2 | [L7749](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_sk.ts#L7749), [L10431](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_sk.ts#L10431) |
| fr | 1 | [L1596](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_fr.ts#L1596) |
| fr_CA | 1 | [L1596](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_fr_CA.ts#L1596) |
| he | 1 | [L3168](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_he.ts#L3168) |
| id | 1 | [L6175](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_id.ts#L6175) |
| kab | 1 | [L10397](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_kab.ts#L10397) |
| nb | 1 | [L1819](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_nb.ts#L1819) |
| pt_BR | 1 | [L1438](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_pt_BR.ts#L1438) |
| pt_PT | 1 | [L8906](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_pt_PT.ts#L8906) |
| ru | 1 | [L9490](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_ru.ts#L9490) |
| tr | 1 | [L9055](https://github.com/keepassxreboot/keepassxc/blob/1c2f23ef5914c0f442a00533def1689857afb5a7/share/translations/keepassxc_tr.ts#L9055) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 45 placeholder missing or mistyped; 41 too few plural forms, English shown; 13 plural form without the count; 3 placeholder the code never fills; 1 broken rich-text tags.

### How I checked

I compiled each shipped .ts file at 2.8.0 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 103 are still the same on `develop` as of ba978178.

### Fix

The files are pulled from Transifex before each release, so these need fixing there by each language's team; a PR here would be overwritten.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
