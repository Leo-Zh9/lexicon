<!-- draft for PCSX2/pcsx2, template: app_bug_report.yaml; fix path: Crowdin -->
**Title:** 35 translations in v2.8.2 show placeholders Qt can't fill (16 languages)

### Describe the bug

In the translation files shipped with v2.8.2, 35 translated strings in 16 languages don't show what the English shows: 16 have a placeholder the code never fills, so users see `%1` or `%n` as text; 10 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 8 also break rich-text tags; 1 are plural forms that leave out or mistype the count.

### What users see

| language | English | translation as shown |
|---|---|---|
| hu_HU | <h2>Save State Warning</h2><p>Installing this update will make your save states <b>incompatible</b>. Please en | <h2>Állapotmentésekkel kapcsolatos figyelmeztetés</ h2><p>Ez a frissítés a jelenlegi állapotmentéseidet <b>has |
| ar_SA | No generic bindings were generated for device '«A»'. The controller/source may not support automatic mapping. | لم يتم إنشاء أي ارتباطات لهذا جهاز التحكم، قد لا يدعم جهاز التحكم التعيين التلقائي. |
| it_IT | Login failed. Error: {}  Please check your username and password, and try again. | Accesso fallito. Errore: %1  Per favore, verifica il tuo nome utente e la tua password e riprova. |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| hu_HU | 6 | [L2177](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_hu-HU.ts#L2177), [L7975](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_hu-HU.ts#L7975), [L9275](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_hu-HU.ts#L9275), [L10095](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_hu-HU.ts#L10095), [L10100](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_hu-HU.ts#L10100) … |
| ar_SA | 5 | [L2699](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_ar-SA.ts#L2699), [L5919](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_ar-SA.ts#L5919), [L20524](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_ar-SA.ts#L20524), [L20603](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_ar-SA.ts#L20603), [L23969](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_ar-SA.ts#L23969) |
| it_IT | 4 | [L7975](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_it-IT.ts#L7975), [L11941](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_it-IT.ts#L11941), [L11946](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_it-IT.ts#L11946), [L16776](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_it-IT.ts#L16776) |
| pl_PL | 3 | [L9299](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_pl-PL.ts#L9299), [L19641](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_pl-PL.ts#L19641), [L20038](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_pl-PL.ts#L20038) |
| ca_ES | 2 | [L20451](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_ca-ES.ts#L20451), [L23643](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_ca-ES.ts#L23643) |
| fi_FI | 2 | [L9275](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_fi-FI.ts#L9275), [L19810](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_fi-FI.ts#L19810) |
| he_IL | 2 | [L117](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_he-IL.ts#L117), [L2183](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_he-IL.ts#L2183) |
| hi_IN | 2 | [L181](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_hi-IN.ts#L181), [L186](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_hi-IN.ts#L186) |
| id_ID | 2 | [L7970](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_id-ID.ts#L7970), [L12306](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_id-ID.ts#L12306) |
| ja_JP | 1 | [L7960](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_ja-JP.ts#L7960) |
| ko_KR | 1 | [L23826](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_ko-KR.ts#L23826) |
| pt_BR | 1 | [L9273](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_pt-BR.ts#L9273) |
| pt_PT | 1 | [L19646](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_pt-PT.ts#L19646) |
| ro_RO | 1 | [L2108](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_ro-RO.ts#L2108) |
| sr_SP | 1 | [L23668](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_sr-SP.ts#L23668) |
| sv_SE | 1 | [L25594](https://github.com/PCSX2/pcsx2/blob/fd9d310ccbb6b8b62c976da8886a3c8fd3a10ff3/pcsx2-qt/Translations/pcsx2-qt_sv-SE.ts#L25594) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 16 placeholder the code never fills; 10 placeholder missing or mistyped; 8 broken rich-text tags; 1 plural form without the count.

### How I checked

I compiled each shipped .ts file at v2.8.2 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 35 are still the same on `master` as of 6025d928.

### Fix

Translations come from Crowdin, so they need fixing there. Several source strings use {} for fmt, and translations that turned it into %1 lose the value.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
