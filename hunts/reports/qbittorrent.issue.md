### qBittorrent & operating system versions

qBittorrent: 5.3.1 (the strings are unchanged on master at 0d3d2406d)
Operating system: all (the strings are in the shipped translation files)
Qt: checked with Qt 6.12.1 lrelease and QTranslator

### What is the problem?

In the 5.3.1 translation files, 67 translated strings in 24 languages (gl 14, ca 6, eu 6, th 6, …) have placeholders Qt can't fill, so users see `% 1`, `1%` or similar instead of the torrent name, path or number. 6 more have a broken `<b>` or `<strong>` tag, so the rest of the text turns bold.

| language | English | what is shown |
|---|---|---|
| th | %1m | % 1 นาที |
| gl | External IPs: %1, %2 | IPs externas: % 1, % 2 |
| fi | '%1' was added. | "% 1" lisättiin. |
| ru | There are %1 more results with the same issue. | Есть ещё 1% результата(-ов) с такой же проблемой. |

I compiled each shipped `.ts` file with lrelease and looked the strings up through QTranslator, the way qBittorrent loads them. Translations come from Transifex, so these need fixing there by each language team; editing the `.ts` files here would be undone by the next sync.

### Steps to reproduce

1. Tools → Options → Behavior → Language: Thai, then restart qBittorrent.
2. Download a torrent with less than an hour left.
3. The ETA column shows "% 1 นาที" instead of the minutes left (`misc.cpp`, `"%1m"`).
4. With Language: Finnish and "torrent added" notifications on, adding a torrent shows `"% 1" lisättiin.` instead of its name.

### Additional context

<details><summary>All affected strings by language (links to the line in release-5.3.1)</summary>

**gl** (14): [L2702](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L2702), [L2968](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L2968), [L3665](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L3665), [L10664](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L10664), [L10669](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L10669), [L10674](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L10674), [L10679](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L10679), [L10684](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L10684), [L10689](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L10689), [L11180](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L11180), [L11185](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L11185), [L12615](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L12615), [L12630](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L12630), [L14023](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_gl.ts#L14023)

**ca** (8): [L1866](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L1866), [L1871](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L1871), [L2285](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L2285), [L2677](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L2677), [L2740](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L2740), [L9474](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L9474), [L12075](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L12075), [L13492](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ca.ts#L13492)

**eu** (6): [L1557](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L1557), [L2662](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L2662), [L2667](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L2667), [L2702](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L2702), [L2770](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L2770), [L9521](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_eu.ts#L9521)

**th** (6): [L2182](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L2182), [L2267](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L2267), [L2355](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L2355), [L4912](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L4912), [L13809](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L13809), [L14134](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_th.ts#L14134)

**ne_NP** (5): [L2182](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ne_NP.ts#L2182), [L2260](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ne_NP.ts#L2260), [L2267](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ne_NP.ts#L2267), [L13440](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ne_NP.ts#L13440), [L14026](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ne_NP.ts#L14026)

**cs** (4): [L1977](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_cs.ts#L1977), [L1987](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_cs.ts#L1987), [L3622](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_cs.ts#L3622), [L9457](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_cs.ts#L9457)

**el** (3): [L1671](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_el.ts#L1671), [L12342](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_el.ts#L12342), [L13997](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_el.ts#L13997)

**ru** (3): [L9825](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ru.ts#L9825), [L10110](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ru.ts#L10110), [L10120](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ru.ts#L10120)

**fa** (2): [L9293](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_fa.ts#L9293), [L13365](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_fa.ts#L13365)

**fi** (2): [L1598](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_fi.ts#L1598), [L2631](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_fi.ts#L2631)

**id** (2): [L1865](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_id.ts#L1865), [L9429](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_id.ts#L9429)

**lv_LV** (2): [L3679](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_lv_LV.ts#L3679), [L4577](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_lv_LV.ts#L4577)

**ro** (2): [L7900](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ro.ts#L7900), [L7905](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ro.ts#L7905)

**uk** (2): [L10106](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_uk.ts#L10106), [L10116](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_uk.ts#L10116)

**zh** (2): [L5955](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_zh_CN.ts#L5955), [L7918](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_zh_CN.ts#L7918)

**ar** (1): [L9595](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_ar.ts#L9595)

**az@latin** (1): [L4728](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_az@latin.ts#L4728)

**bg** (1): [L1656](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_bg.ts#L1656)

**es** (1): [L3726](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_es.ts#L3726)

**mn_MN** (1): [L4645](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_mn_MN.ts#L4645)

**pl** (1): [L1547](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_pl.ts#L1547)

**sk** (1): [L2156](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_sk.ts#L2156)

**sl** (1): [L12634](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_sl.ts#L12634)

**vi** (1): [L3817](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_vi.ts#L3817)

**zh_TW** (1): [L9961](https://github.com/qbittorrent/qBittorrent/blob/f3cfbccd42dc07e7aa174b525f6d6dfd2d0595a0/src/lang/qbittorrent_zh_TW.ts#L9961)

</details>

Found while bug hunting translation files with lexicon, a tool I built.

### Log(s) & preferences file(s)

n/a (the strings are in the shipped translation files)
