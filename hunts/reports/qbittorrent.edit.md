67 translated strings in 24 languages show "% 1" or "1%" instead of names and numbers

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

Qt only fills `%` followed by a number, so `% 1` and `1%` stay on screen as typed. Every string listed is still used by the 5.3.1 code, and every language here is bundled and in the language list. I compiled each shipped `.ts` file with lrelease and looked the strings up through QTranslator, the way qBittorrent loads them. Translations come from Transifex, so these need fixing there by each language team; editing the `.ts` files here would be undone by the next sync.

### Steps to reproduce

1. Tools → Options → Behavior → Language: Thai, then restart qBittorrent.
2. Download a torrent with between 1 and 60 minutes left.
3. The ETA column shows "% 1 นาที" instead of the minutes left (`misc.cpp`, `"%1m"`).
4. With Language: Finnish and Tools → Options → Advanced → "Display notifications for added torrents" on, adding a torrent shows the notification `"% 1" lisättiin.` instead of its name.

Reproduced in the official 5.3.1 AppImage (x86_64) on Linux. Screenshots: the ETA column in Thai, the notification in Finnish.

### Additional context

<details><summary>All affected strings by language (line numbers in the translation files at release-5.3.1)</summary>

**gl** (14, `qbittorrent_gl.ts`): 2702, 2968, 3665, 10664, 10669, 10674, 10679, 10684, 10689, 11180, 11185, 12615, 12630, 14023

**ca** (8, `qbittorrent_ca.ts`): 1866, 1871, 2285, 2677, 2740, 9474, 12075, 13492

**eu** (6, `qbittorrent_eu.ts`): 1557, 2662, 2667, 2702, 2770, 9521

**th** (6, `qbittorrent_th.ts`): 2182, 2267, 2355, 4912, 13809, 14134

**ne_NP** (5, `qbittorrent_ne_NP.ts`): 2182, 2260, 2267, 13440, 14026

**cs** (4, `qbittorrent_cs.ts`): 1977, 1987, 3622, 9457

**el** (3, `qbittorrent_el.ts`): 1671, 12342, 13997

**ru** (3, `qbittorrent_ru.ts`): 9825, 10110, 10120

**fa** (2, `qbittorrent_fa.ts`): 9293, 13365

**fi** (2, `qbittorrent_fi.ts`): 1598, 2631

**id** (2, `qbittorrent_id.ts`): 1865, 9429

**lv_LV** (2, `qbittorrent_lv_LV.ts`): 3679, 4577

**ro** (2, `qbittorrent_ro.ts`): 7900, 7905

**uk** (2, `qbittorrent_uk.ts`): 10106, 10116

**zh** (2, `qbittorrent_zh_CN.ts`): 5955, 7918

**ar** (1, `qbittorrent_ar.ts`): 9595

**az@latin** (1, `qbittorrent_az@latin.ts`): 4728

**bg** (1, `qbittorrent_bg.ts`): 1656

**es** (1, `qbittorrent_es.ts`): 3726

**mn_MN** (1, `qbittorrent_mn_MN.ts`): 4645

**pl** (1, `qbittorrent_pl.ts`): 1547

**sk** (1, `qbittorrent_sk.ts`): 2156

**sl** (1, `qbittorrent_sl.ts`): 12634

**vi** (1, `qbittorrent_vi.ts`): 3817

**zh_TW** (1, `qbittorrent_zh_TW.ts`): 9961

</details>

Found while bug hunting translation files with lexicon, a tool I built.

### Log(s) & preferences file(s)

n/a (the strings are in the shipped translation files)
