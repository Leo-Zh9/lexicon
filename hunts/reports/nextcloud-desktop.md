<!-- draft for nextcloud/desktop, template: BUG_REPORT.yml; fix path: Transifex -->
**Title:** 370 translations in v35.0.6 show placeholders Qt can't fill (36 languages)

### Describe the bug

In the translation files shipped with v35.0.6, 370 translated strings in 36 languages don't show what the English shows: 324 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 38 are plural messages with fewer forms than Qt uses for the language, so Qt shows the English text instead; 3 are plural forms that leave out or mistype the count; 3 have a placeholder the code never fills, so users see `%1` or `%n` as text; 2 also break rich-text tags.

### What users see

| language | English | translation as shown |
|---|---|---|
| ga | Open «A» locally | Oscail % 1 go háitiúil |
| fa | «A» in use | 1% در استفاده |
| lo | «A» second(s) ago | «A» second(s) ago (n = 0) |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| ga | 214 | [L142](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ga.ts#L142), [L147](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ga.ts#L147), [L490](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ga.ts#L490), [L495](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ga.ts#L495), [L500](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ga.ts#L500) … |
| fa | 33 | [L1331](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_fa.ts#L1331), [L1414](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_fa.ts#L1414), [L1419](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_fa.ts#L1419), [L1460](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_fa.ts#L1460), [L1465](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_fa.ts#L1465) … |
| lo | 25 | [L2836](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_lo.ts#L2836), [L2842](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_lo.ts#L2842), [L2848](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_lo.ts#L2848), [L2854](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_lo.ts#L2854), [L2860](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_lo.ts#L2860) … |
| mk | 14 | [L1207](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_mk.ts#L1207), [L2826](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_mk.ts#L2826), [L2832](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_mk.ts#L2832), [L2838](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_mk.ts#L2838), [L2844](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_mk.ts#L2844) … |
| bg_BG | 12 | [L2136](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_bg.ts#L2136), [L2379](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_bg.ts#L2379), [L2398](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_bg.ts#L2398), [L2596](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_bg.ts#L2596), [L3006](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_bg.ts#L3006) … |
| es_GT | 9 | [L9](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_GT.ts#L9), [L81](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_GT.ts#L81), [L86](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_GT.ts#L86), [L91](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_GT.ts#L91), [L96](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_GT.ts#L96) … |
| el | 7 | [L2502](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_el.ts#L2502), [L3082](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_el.ts#L3082), [L4395](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_el.ts#L4395), [L4640](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_el.ts#L4640), [L5288](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_el.ts#L5288) … |
| ko | 7 | [L2136](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ko.ts#L2136), [L2586](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ko.ts#L2586), [L5245](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ko.ts#L5245), [L5258](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ko.ts#L5258), [L5266](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ko.ts#L5266) … |
| ug | 7 | [L984](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ug.ts#L984), [L1909](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ug.ts#L1909), [L8350](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ug.ts#L8350), [L8355](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ug.ts#L8355), [L8360](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ug.ts#L8360) … |
| nb_NO | 5 | [L3401](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_nb_NO.ts#L3401), [L3965](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_nb_NO.ts#L3965), [L5775](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_nb_NO.ts#L5775), [L5804](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_nb_NO.ts#L5804), [L6960](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_nb_NO.ts#L6960) |
| gl | 3 | [L1482](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_gl.ts#L1482), [L1976](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_gl.ts#L1976), [L5280](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_gl.ts#L5280) |
| tr | 3 | [L3082](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_tr.ts#L3082), [L4277](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_tr.ts#L4277), [L5173](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_tr.ts#L5173) |
| af | 2 | [L4311](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_af.ts#L4311), [L4316](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_af.ts#L4316) |
| es_AR | 2 | [L651](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_AR.ts#L651), [L6623](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_AR.ts#L6623) |
| hu_HU | 2 | [L3582](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_hu.ts#L3582), [L6123](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_hu.ts#L6123) |
| oc | 2 | [L2824](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_oc.ts#L2824), [L2952](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_oc.ts#L2952) |
| pt_PT | 2 | [L3072](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_pt.ts#L3072), [L3077](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_pt.ts#L3077) |
| uk | 2 | [L6141](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_uk.ts#L6141), [L8454](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_uk.ts#L8454) |
| zh_HK | 2 | [L1964](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_zh_HK.ts#L1964), [L3064](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_zh_HK.ts#L3064) |
| br | 1 | [L393](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_br.ts#L393) |
| ca | 1 | [L1210](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ca.ts#L1210) |
| eo | 1 | [L6038](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_eo.ts#L6038) |
| es_CL | 1 | [L4297](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_CL.ts#L4297) |
| es_CO | 1 | [L4297](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_CO.ts#L4297) |
| es_CR | 1 | [L4297](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_CR.ts#L4297) |
| es_DO | 1 | [L4297](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_DO.ts#L4297) |
| es_EC | 1 | [L5050](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_EC.ts#L5050) |
| es_HN | 1 | [L4297](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_HN.ts#L4297) |
| es_MX | 1 | [L5071](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_MX.ts#L5071) |
| es_SV | 1 | [L4297](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_es_SV.ts#L4297) |
| it | 1 | [L2996](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_it.ts#L2996) |
| ja_JP | 1 | [L6099](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_ja.ts#L6099) |
| pl | 1 | [L1492](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_pl.ts#L1492) |
| sc | 1 | [L2991](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_sc.ts#L2991) |
| th_TH | 1 | [L1202](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_th.ts#L1202) |
| zh_CN | 1 | [L1228](https://github.com/nextcloud/desktop/blob/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations/client_zh_CN.ts#L1228) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 324 placeholder missing or mistyped; 38 too few plural forms, English shown; 3 plural form without the count; 3 placeholder the code never fills; 2 broken rich-text tags.

### How I checked

I compiled each shipped .ts file at v35.0.6 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 370 are still the same on `master` as of eabffc42.

### Fix

Same kind of problem as #9558, which was fixed on Transifex. Transifex now warns about broken placeholders, but these were already in place or got past the warning.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
