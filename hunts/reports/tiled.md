<!-- draft for mapeditor/tiled, template: bug_report.yaml; fix path: Hosted Weblate -->
<!-- AI policy: none -->
**Title:** 43 translations in v1.12.2 show placeholders Qt can't fill (8 languages)

### Describe the bug

In the translation files shipped with v1.12.2, 43 translated strings in 8 languages don't show what the English shows: 32 are plural forms that leave out or mistype the count; 10 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 1 have a placeholder the code never fills, so users see `%1` or `%n` as text.

### What users see

| language | English | translation as shown |
|---|---|---|
| ta | Duplicate 3 Object(s) | %N பொருள்களை நகல் (n = 3) |
| th | Usage:   «A» [options] [files...] | การใช้งาน:   % 1 [ตัวเลือก] [ไฟล์ ... ] |
| fi | Unsupported map orientation: "«A»" | Kartan suuntaa ei tueta: "% 1" |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| ta | 25 | [L3077](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_ta.ts#L3077), [L3085](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_ta.ts#L3085), [L3163](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_ta.ts#L3163), [L3964](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_ta.ts#L3964), [L3972](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_ta.ts#L3972) … |
| th | 5 | [L352](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_th.ts#L352), [L658](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_th.ts#L658), [L3327](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_th.ts#L3327), [L4786](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_th.ts#L4786), [L7286](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_th.ts#L7286) |
| fi | 3 | [L1261](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_fi.ts#L1261), [L4759](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_fi.ts#L4759), [L6848](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_fi.ts#L6848) |
| nl | 3 | [L7780](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_nl.ts#L7780), [L7788](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_nl.ts#L7788), [L7986](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_nl.ts#L7986) |
| de | 2 | [L7780](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_de.ts#L7780), [L7804](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_de.ts#L7804) |
| it | 2 | [L4226](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_it.ts#L4226), [L4883](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_it.ts#L4883) |
| ru_RU | 2 | [L5421](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_ru.ts#L5421), [L8137](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_ru.ts#L8137) |
| bg_BG | 1 | [L4226](https://github.com/mapeditor/tiled/blob/1fd984638f9898af920103799bcd68b467287295/translations/tiled_bg.ts#L4226) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 32 plural form without the count; 10 placeholder missing or mistyped; 1 placeholder the code never fills.

### How I checked

I compiled each shipped .ts file at v1.12.2 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 43 are still the same on `master` as of e165dd45.

### Fix

Translations come from Hosted Weblate, whose Qt format check (`qt-format`, `qt-plural-format`) flags these for translators.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
