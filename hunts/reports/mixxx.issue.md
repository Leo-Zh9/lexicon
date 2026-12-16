### Bug Description

In the 2.5.6 translations, 104 strings in 26 languages (ru 21, fa 18, he 10, zh 5, zh_HK 5, …) show a placeholder as typed or lose the number:

- 60 have `% 1`, `1%` or a hard-coded `1` where the code passes a value. Qt only fills `%` followed by a number, so these stay on screen as typed.
- 20 add `%1` or `%n` to a string the code translates without a value, so the marker itself is shown (Persian library headers, Italian beat-jump tooltips).
- 24 plural forms drop the count. In Russian, every "… of %n track(s)" progress message says "one track" for 21, 31, … tracks.

| language | English | what is shown |
|---|---|---|
| da | Deck %1 | Pladespiller 1 |
| fa | Album | کل %n آلبوم |
| he | Microphone %1 | מיקרופון 1% |
| ru | Setting color of %n track(s) | Установка цвета одного трека |
| it | Jump forward by 1 beat. | Salta in avanti di %1 battuta. |

Steps to reproduce:

1. Preferences → Interface → Locale: Danish, then restart Mixxx.
2. Right-click one track in the library and open Load to → Deck: every deck entry reads "Pladespiller 1".
3. With Locale: Persian, the library's Album and Artist column headers read "کل %n آلبوم" and "کل %n هنرمند".

Reproduced in 2.5.6 from the Mixxx PPA (Ubuntu 24.04, arm64). Screenshots: the Load to → Deck menu in Danish, the library headers in Persian.

Every string listed is still used by the 2.5.6 code, every language here is in the Locale list, and the text matches the `.qm` files shipped in `res/translations`. I compiled the `.ts` files with lrelease and looked the strings up through QTranslator, the way Mixxx loads them. The translations come from Transifex, so they need fixing there.

<details><summary>All affected strings by language (line numbers in the translation files at 2.5.6)</summary>

**ru** (21, `mixxx_ru.ts`): 16130, 16135, 16183, 16193, 16198, 16208, 16213, 16218, 16223, 16228, 16233, 16238, 16243, 16248, 16253, 16258, 16263, 16268, 16273, 16435, 16440

**fa** (18, `mixxx_fa.ts`): 315, 325, 610, 620, 966, 7115, 8250, 8256, 8533, 8538, 9150, 9170, 9178, 9198, 9206, 9226, 15672, 15692

**he** (10, `mixxx_he.ts`): 484, 961, 966, 971, 981, 986, 1337, 1342, 1347, 1352

**zh** (5, `mixxx_zh.ts`): 2313, 2692, 2833, 3853, 4436

**zh_HK** (5, `mixxx_zh_HK.ts`): 2320, 2699, 2840, 3863, 4446

**zh_CN** (4, `mixxx_zh_CN.ts`): 2307, 2827, 3847, 4430

**zh_TW** (4, `mixxx_zh_TW.ts`): 2307, 2686, 3847, 4431

**ca** (3, `mixxx_ca.ts`): 2307, 2747, 2752

**es_419** (3, `mixxx_es_419.ts`): 2757, 4412, 9557

**es_AR** (3, `mixxx_es_AR.ts`): 2757, 4412, 9557

**es_CO** (3, `mixxx_es_CO.ts`): 2757, 4412, 9557

**es_ES** (3, `mixxx_es_ES.ts`): 2757, 4412, 9557

**es_MX** (3, `mixxx_es_MX.ts`): 2757, 4412, 9557

**it** (3, `mixxx_it.ts`): 13523, 13548, 14929

**da** (2, `mixxx_da.ts`): 11299, 15991

**es** (2, `mixxx_es.ts`): 4430, 9575

**hu** (2, `mixxx_hu.ts`): 1250, 1255

**sl** (2, `mixxx_sl.ts`): 9549, 16230

**de** (1, `mixxx_de.ts`): 83

**fr** (1, `mixxx_fr.ts`): 16221

**gl** (1, `mixxx_gl.ts`): 12083

**hi_IN** (1, `mixxx_hi_IN.ts`): 16078

**lt** (1, `mixxx_lt.ts`): 483

**pl** (1, `mixxx_pl.ts`): 1908

**sr** (1, `mixxx_sr.ts`): 15245

**vi** (1, `mixxx_vi.ts`): 11784

</details>

Found while bug hunting translation files with lexicon, a tool I built.

### Version

2.5.6 (the strings are unchanged on main at 9110e86d2)

### OS

All (the strings are in the shipped translation files)
