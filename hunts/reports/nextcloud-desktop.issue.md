### ⚠️ Before submitting, please verify the following: ⚠️

- [x] This is a **bug**, not a question or a configuration issue.
- [x] This issue is **not** already reported on Github (I have searched for it).
- [x] Nextcloud Server and Desktop Client are **up to date**. See [Server Maintenance and Release Schedule](https://github.com/nextcloud/server/wiki/Maintenance-and-Release-Schedule) and [Desktop Releases](https://nextcloud.com/install/#install-clients) for supported versions.
- [x] I agree to follow Nextcloud's [Code of Conduct](https://nextcloud.com/contribute/code-of-conduct/)

### Bug description

In the 35.0.6 translation files, 371 translated strings in 36 languages (366 still used by the client) have placeholders that Qt can't fill, so users see `% 1`, `1%` or similar instead of the file name, account or number. It's the same problem as #9558 (Chinese), in other languages. Most are Irish (214), Persian (33) and Lao (25); in Lao, plural messages have one form where Qt expects two, so Qt falls back to the source text (those Lao entries are untranslated English already).

| language | English | what is shown |
|---|---|---|
| ga | In %1 | I % 1 |
| fa | %1 in use | 1% در استفاده |
| bg_BG | File %1 cannot be uploaded because another file with the same name, differing on | Файл% 1 не може да бъде качен, тъй като съществува друг файл със същото име, сам |
| lo | %1 second(s) ago | «A» second(s) ago (n = 0) |

«A» is the value the client passes in.

### Steps to reproduce

1. Set the OS language to Irish (Gaeilge), or start the client with `--set-language ga`.
2. Open the main window and hover an entry in the activity list.
3. The location tooltip (`qsTr("In %1")` in `ActivityItem.qml`) reads "I % 1" instead of the folder. Screen readers get "Oscail % 1 go háitiúil" for "Open %1 locally" on the same item.

### Expected behavior

The folder, file name or number in place of `% 1`, as in English.

### Which files are affected by this bug

`translations/client_*.ts`, 36 languages (full list below)

### Operating system

All (the strings are in the shipped translation files)

### Which version of the operating system you are running.

n/a

### Installation method

n/a

### Nextcloud Server version

n/a (client strings)

### Nextcloud Desktop Client version

35.0.6; unchanged on `master` at eabffc426

### Did this occur after an update or on a clean installation?

n/a

### Are you using the Nextcloud Server Encryption module?

n/a

### Additional info

I compiled each shipped `.ts` file with Qt's lrelease and looked these strings up through QTranslator, the way the client does; each one shows the placeholder as text, drops the value, or falls back to English. The translations come from Transifex, so they need fixing there.

<details><summary>All affected strings by language (line numbers in <a href="https://github.com/nextcloud/desktop/tree/24f5fe9fa587905ce19f46b54b1f6a61615c384c/translations">translations/ at 35.0.6</a>)</summary>

**ga** (214, `client_ga.ts`): 142, 147, 490, 495, 500, 505, 510, 725, 742, 747, 921, 926, 931, 1211, 1331, 1364, 1404, 1409, 1414, 1419, 1465, 1471, 1477, 1482, 1487, 1492, 1497, 1507, 1515, 1911, 1949, 1960, 1976, 1989, 2080, 2098, 2104, 2136, 2146, 2151, 2156, 2172, 2177, 2182, 2192, 2215, 2312, 2317, 2342, 2398, 2544, 2576, 2586, 2596, 2664, 2680, 2685, 2691, 2696, 2837, 2849, 2855, 2917, 2923, 2929, 2935, 2960, 2965, 2971, 2976, 2981, 2986, 2991, 2996, 3001, 3006, 3011, 3026, 3045, 3062, 3072, 3077, 3082, 3095, 3174, 3320, 3402, 3407, 3423, 3429, 3455, 3466, 3478, 3484, 3490, 3567, 3572, 3577, 3582, 3587, 3611, 3818, 3966, 4034, 4095, 4267, 4312, 4337, 4352, 4401, 4634, 4639, 4644, 4649, 4659, 4664, 4669, 4754, 4961, 4971, 5025, 5041, 5059, 5064, 5075, 5090, 5095, 5101, 5106, 5111, 5131, 5139, 5144, 5149, 5154, 5166, 5171, 5179, 5190, 5198, 5203, 5220, 5225, 5240, 5248, 5253, 5261, 5269, 5279, 5284, 5289, 5297, 5302, 5308, 5314, 5324, 5342, 5347, 5374, 5379, 5384, 5395, 5424, 5566, 5647, 5780, 5785, 5795, 5809, 5856, 5995, 6007, 6014, 6114, 6127, 6132, 6148, 6163, 6168, 6173, 6178, 6288, 6294, 6300, 6355, 6434, 6439, 6551, 6564, 6569, 6574, 6865, 6870, 6896, 6914, 6924, 6945, 6950, 6955, 6965, 6970, 6995, 7094, 7177, 7182, 7187, 7192, 7197, 8251, 8426, 8431, 8453, 8505, 8648

**fa** (33, `client_fa.ts`): 1331, 1414, 1419, 1460, 1465, 2971, 2976, 2981, 2986, 2991, 2996, 3001, 3026, 3484, 3490, 3577, 3582, 3587, 4485, 5127, 5135, 5175, 5244, 5265, 5310, 5338, 5380, 5420, 6003, 6122, 6127, 6143, 8643

**lo** (25, `client_lo.ts`): 2836, 2842, 2848, 2854, 2860, 2866, 2872, 2939, 2959, 2970, 2975, 2980, 2985, 2995, 3005, 3495, 5849, 6585, 6792, 6797, 6802, 7082, 7093, 7110, 7369

**mk** (14, `client_mk.ts`): 1207, 2826, 2832, 2838, 2844, 2949, 2960, 2965, 2970, 2975, 2985, 2995, 7055, 7066

**bg_BG** (12, `client_bg.ts`): 2136, 2379, 2398, 2596, 3006, 3611, 5338, 5380, 6123, 6144, 6920, 8644

**es_GT** (9, `client_es_GT.ts`): 9, 81, 86, 91, 96, 101, 106, 297, 4421

**ug** (8, `client_ug.ts`): 984, 1909, 4429, 8350, 8355, 8360, 8365, 8370

**el** (7, `client_el.ts`): 2502, 3082, 4395, 4640, 5288, 5333, 6915

**ko** (7, `client_ko.ts`): 2136, 2586, 5245, 5258, 5266, 5311, 8450

**nb_NO** (5, `client_nb_NO.ts`): 3401, 3965, 5775, 5804, 6960

**gl** (3, `client_gl.ts`): 1482, 1976, 5280

**tr** (3, `client_tr.ts`): 3082, 4277, 5173

**af** (2, `client_af.ts`): 4311, 4316

**es_AR** (2, `client_es_AR.ts`): 651, 6623

**hu_HU** (2, `client_hu.ts`): 3582, 6123

**oc** (2, `client_oc.ts`): 2824, 2952

**pt_PT** (2, `client_pt.ts`): 3072, 3077

**uk** (2, `client_uk.ts`): 6141, 8454

**zh_HK** (2, `client_zh_HK.ts`): 1964, 3064

**br** (1, `client_br.ts`): 393

**ca** (1, `client_ca.ts`): 1210

**eo** (1, `client_eo.ts`): 6038

**es_CL** (1, `client_es_CL.ts`): 4297

**es_CO** (1, `client_es_CO.ts`): 4297

**es_CR** (1, `client_es_CR.ts`): 4297

**es_DO** (1, `client_es_DO.ts`): 4297

**es_EC** (1, `client_es_EC.ts`): 5050

**es_HN** (1, `client_es_HN.ts`): 4297

**es_MX** (1, `client_es_MX.ts`): 5071

**es_SV** (1, `client_es_SV.ts`): 4297

**it** (1, `client_it.ts`): 2996

**ja_JP** (1, `client_ja.ts`): 6099

**pl** (1, `client_pl.ts`): 1492

**sc** (1, `client_sc.ts`): 2991

**th_TH** (1, `client_th.ts`): 1202

**zh_CN** (1, `client_zh_CN.ts`): 1228

</details>

Found while bug hunting translation files with lexicon, a tool I built.



