<!-- draft for mixxxdj/mixxx, template: bug.yaml; fix path: Transifex -->
**Title:** 107 translations in 2.5.6 show placeholders Qt can't fill (27 languages)

### Describe the bug

In the translation files shipped with 2.5.6, 107 translated strings in 27 languages don't show what the English shows: 60 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 24 are plural forms that leave out or mistype the count; 23 have a placeholder the code never fills, so users see `%1` or `%n` as text.

### What users see

| language | English | translation as shown |
|---|---|---|
| ru | Importing metadata of 21 track(s) from file tags | Импорт метаданных одного трека из файловых тегов (n = 21) |
| fa | Album | کل %n آلبوم |
| he | <b>Error with settings for '«A»':</b><br> | שגיאה בהגדרות '% 1': 12 |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| ru | 21 | [L16130](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_ru.ts#L16130), [L16135](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_ru.ts#L16135), [L16183](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_ru.ts#L16183), [L16193](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_ru.ts#L16193), [L16198](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_ru.ts#L16198) … |
| fa | 18 | [L315](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_fa.ts#L315), [L325](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_fa.ts#L325), [L610](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_fa.ts#L610), [L620](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_fa.ts#L620), [L966](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_fa.ts#L966) … |
| he | 10 | [L484](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_he.ts#L484), [L961](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_he.ts#L961), [L966](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_he.ts#L966), [L971](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_he.ts#L971), [L981](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_he.ts#L981) … |
| zh | 5 | [L2313](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh.ts#L2313), [L2692](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh.ts#L2692), [L2833](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh.ts#L2833), [L3853](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh.ts#L3853), [L4436](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh.ts#L4436) |
| zh_HK | 5 | [L2320](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_HK.ts#L2320), [L2699](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_HK.ts#L2699), [L2840](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_HK.ts#L2840), [L3863](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_HK.ts#L3863), [L4446](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_HK.ts#L4446) |
| zh_CN | 4 | [L2307](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_CN.ts#L2307), [L2827](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_CN.ts#L2827), [L3847](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_CN.ts#L3847), [L4430](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_CN.ts#L4430) |
| zh_TW | 4 | [L2307](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_TW.ts#L2307), [L2686](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_TW.ts#L2686), [L3847](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_TW.ts#L3847), [L4431](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_zh_TW.ts#L4431) |
| ca | 3 | [L2307](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_ca.ts#L2307), [L2747](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_ca.ts#L2747), [L2752](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_ca.ts#L2752) |
| es_419 | 3 | [L2757](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_419.ts#L2757), [L4412](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_419.ts#L4412), [L9557](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_419.ts#L9557) |
| es_AR | 3 | [L2757](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_AR.ts#L2757), [L4412](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_AR.ts#L4412), [L9557](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_AR.ts#L9557) |
| es_CO | 3 | [L2757](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_CO.ts#L2757), [L4412](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_CO.ts#L4412), [L9557](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_CO.ts#L9557) |
| es_ES | 3 | [L2757](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_ES.ts#L2757), [L4412](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_ES.ts#L4412), [L9557](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_ES.ts#L9557) |
| es_MX | 3 | [L2757](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_MX.ts#L2757), [L4412](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_MX.ts#L4412), [L9557](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es_MX.ts#L9557) |
| it | 3 | [L13523](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_it.ts#L13523), [L13548](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_it.ts#L13548), [L14929](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_it.ts#L14929) |
| pl | 3 | [L1908](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_pl.ts#L1908), [L4689](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_pl.ts#L4689), [L4694](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_pl.ts#L4694) |
| da | 2 | [L11299](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_da.ts#L11299), [L15991](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_da.ts#L15991) |
| es | 2 | [L4430](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es.ts#L4430), [L9575](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_es.ts#L9575) |
| hu | 2 | [L1250](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_hu.ts#L1250), [L1255](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_hu.ts#L1255) |
| sl | 2 | [L9549](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_sl.ts#L9549), [L16230](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_sl.ts#L16230) |
| cs | 1 | [L16343](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_cs.ts#L16343) |
| de | 1 | [L83](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_de.ts#L83) |
| fr | 1 | [L16221](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_fr.ts#L16221) |
| gl | 1 | [L12083](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_gl.ts#L12083) |
| hi_IN | 1 | [L16078](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_hi_IN.ts#L16078) |
| lt | 1 | [L483](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_lt.ts#L483) |
| sr | 1 | [L15245](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_sr.ts#L15245) |
| vi | 1 | [L11784](https://github.com/mixxxdj/mixxx/blob/3ebac449e7e5fe2a0186596657696e87ce8b0e56/res/translations/mixxx_vi.ts#L11784) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 60 placeholder missing or mistyped; 24 plural form without the count; 23 placeholder the code never fills.

### How I checked

I compiled each shipped .ts file at 2.5.6 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 107 are still the same on `main` as of 9110e86d.

### Fix

Translations come from Transifex (.tx), so they need fixing there.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
