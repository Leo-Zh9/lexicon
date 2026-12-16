<!-- draft for qbittorrent/qBittorrent, template: bug_report.yml; fix path: Transifex -->
<!-- AI policy: human must submit -->
**Title:** 73 translations in release-5.3.1 show placeholders Qt can't fill (25 languages)

### Describe the bug

In the translation files shipped with release-5.3.1, 73 translated strings in 25 languages don't show what the English shows: 66 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 6 also break rich-text tags; 1 have a placeholder the code never fills, so users see `%1` or `%n` as text.

### What users see

| language | English | translation as shown |
|---|---|---|
| gl | Torrent download finished. Torrent: "«A»" | Rematou a descarga do torrent. Torrent: "% 1" |
| ca | Single number: <b>1x25;</b> matches episode 25 of season one | Un únic número: <b>1x25;<b> coincideix amb l'episodi 25 de la temporada u. |
| eu | Torrent "«A»" has finished downloading | "% 1" torrenta deskargatzen amaitu da |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| gl | 14 | [L2702](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L2702), [L2968](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L2968), [L3665](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L3665), [L10664](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L10664), [L10669](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L10669) … |
| ca | 8 | [L1866](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L1866), [L1871](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L1871), [L2285](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L2285), [L2677](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L2677), [L2740](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L2740) … |
| eu | 6 | [L1557](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L1557), [L2662](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L2662), [L2667](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L2667), [L2702](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L2702), [L2770](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L2770) … |
| th | 6 | [L2182](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L2182), [L2267](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L2267), [L2355](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L2355), [L4912](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L4912), [L13809](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L13809) … |
| ne_NP | 5 | [L2182](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ne_NP.ts#L2182), [L2260](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ne_NP.ts#L2260), [L2267](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ne_NP.ts#L2267), [L13440](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ne_NP.ts#L13440), [L14026](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ne_NP.ts#L14026) |
| cs | 4 | [L1977](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_cs.ts#L1977), [L1987](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_cs.ts#L1987), [L3622](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_cs.ts#L3622), [L9457](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_cs.ts#L9457) |
| el | 3 | [L1671](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_el.ts#L1671), [L12342](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_el.ts#L12342), [L13997](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_el.ts#L13997) |
| ru | 3 | [L9825](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ru.ts#L9825), [L10110](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ru.ts#L10110), [L10120](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ru.ts#L10120) |
| fa | 2 | [L9293](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_fa.ts#L9293), [L13365](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_fa.ts#L13365) |
| fi | 2 | [L1598](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_fi.ts#L1598), [L2631](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_fi.ts#L2631) |
| id | 2 | [L1865](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_id.ts#L1865), [L9429](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_id.ts#L9429) |
| lv_LV | 2 | [L3679](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_lv_LV.ts#L3679), [L4577](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_lv_LV.ts#L4577) |
| ro | 2 | [L7900](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ro.ts#L7900), [L7905](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ro.ts#L7905) |
| uk | 2 | [L10106](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_uk.ts#L10106), [L10116](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_uk.ts#L10116) |
| zh | 2 | [L5955](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_zh_CN.ts#L5955), [L7918](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_zh_CN.ts#L7918) |
| ar | 1 | [L9595](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ar.ts#L9595) |
| az@latin | 1 | [L4728](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_az@latin.ts#L4728) |
| bg | 1 | [L1656](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_bg.ts#L1656) |
| es | 1 | [L3726](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_es.ts#L3726) |
| mn_MN | 1 | [L4645](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_mn_MN.ts#L4645) |
| pl | 1 | [L1547](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_pl.ts#L1547) |
| sk | 1 | [L2156](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_sk.ts#L2156) |
| sl | 1 | [L12634](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_sl.ts#L12634) |
| vi | 1 | [L3817](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_vi.ts#L3817) |
| zh_TW | 1 | [L9961](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_zh_TW.ts#L9961) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 66 placeholder missing or mistyped; 6 broken rich-text tags; 1 placeholder the code never fills.

### How I checked

I compiled each shipped .ts file at release-5.3.1 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 73 are still the same on `master` as of 0d3d2406.

### Fix

Translations come from Transifex (CONTRIBUTING.md), so the fix belongs there; editing the .ts files here would be undone by the next sync.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
