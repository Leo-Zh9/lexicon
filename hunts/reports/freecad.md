<!-- draft for FreeCAD/FreeCAD, template: 1-FUNCTIONAL_PROBLEM_REPORT.yml; fix path: Crowdin -->
**Title:** 251 translations in 26.3 show placeholders Qt can't fill (19 languages)

### Describe the bug

In the translation files shipped with 26.3, 251 translated strings in 19 languages don't show what the English shows: 241 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 8 also break rich-text tags; 1 are plural messages with fewer forms than Qt uses for the language, so Qt shows the English text instead; 1 have a placeholder the code never fills, so users see `%1` or `%n` as text.

### What users see

| language | English | translation as shown |
|---|---|---|
| ta | «A» Help | % 1 உதவி |
| id | «A» Help | % 1 Bantuan |
| he | Invalid property name '«A»' | שם מאפיין לא חוקי '% 1' |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| ta | 105 | [L498](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ta.ts#L498), [L511](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ta.ts#L511), [L721](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ta.ts#L721), [L739](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ta.ts#L739), [L986](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ta.ts#L986) … |
| id | 76 | [L543](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_id.ts#L543), [L1447](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_id.ts#L1447), [L1457](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_id.ts#L1457), [L1467](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_id.ts#L1467), [L1477](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_id.ts#L1477) … |
| he | 32 | [L988](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_he.ts#L988), [L1219](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_he.ts#L1219), [L1729](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_he.ts#L1729), [L1997](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_he.ts#L1997), [L2191](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_he.ts#L2191) … |
| vi | 10 | [L1431](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_vi.ts#L1431), [L1441](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_vi.ts#L1441), [L1451](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_vi.ts#L1451), [L1461](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_vi.ts#L1461), [L1509](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_vi.ts#L1509) … |
| ms | 7 | [L498](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ms.ts#L498), [L506](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ms.ts#L506), [L511](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ms.ts#L511), [L721](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ms.ts#L721), [L739](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ms.ts#L739) … |
| bg | 3 | [L1406](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_bg.ts#L1406), [L1654](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_bg.ts#L1654), [L2934](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_bg.ts#L2934) |
| es-ES | 3 | [L2189](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_es-ES.ts#L2189), [L2199](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_es-ES.ts#L2199), [L8055](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_es-ES.ts#L8055) |
| kab | 3 | [L337](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_kab.ts#L337), [L1687](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_kab.ts#L1687), [L4343](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_kab.ts#L4343) |
| pl | 2 | [L991](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_pl.ts#L991), [L9325](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_pl.ts#L9325) |
| af | 1 | [L1696](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_af.ts#L1696) |
| el | 1 | [L1666](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_el.ts#L1666) |
| es-AR | 1 | [L8059](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_es-AR.ts#L8059) |
| fil | 1 | [L6577](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_fil.ts#L6577) |
| fr | 1 | [L5149](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_fr.ts#L5149) |
| ka | 1 | [L7743](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ka.ts#L7743) |
| lo | 1 | [L8100](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_lo.ts#L8100) |
| pt-PT | 1 | [L1210](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_pt-PT.ts#L1210) |
| ru | 1 | [L5832](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_ru.ts#L5832) |
| zh-TW | 1 | [L6314](https://github.com/FreeCAD/FreeCAD/blob/bdfd04f951df2520c80ef7229a83e37b1d89d4a2/src/Gui/Language/FreeCAD_zh-TW.ts#L6314) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 241 placeholder missing or mistyped; 8 broken rich-text tags; 1 too few plural forms, English shown; 1 placeholder the code never fills.

### How I checked

I compiled each shipped .ts file at 26.3 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 251 are still the same on `main` as of a0659e0f.

### Fix

Translations come from Crowdin, so they need fixing there; Crowdin's QA check for placeholders can flag them for translators.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
