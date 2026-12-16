**OS and Version (please complete the following information):**
 - Operating System: Linux (Ubuntu 24.04); the strings are in the shipped translation files, so every platform is affected
 - Shotcut Version: 26.11.15, official AppImage (the strings are unchanged on master at 932969141)

**Describe the bug**

74 translated strings in 16 languages (he_IL 23, ga 13, hu_HU 7, fr 6, ar 4, …) have a placeholder Qt can't fill, so users see `% 1`, `1%` or similar instead of the clip, marker or number. Qt only fills `%` followed by a number, so these stay on screen as typed. Every string listed is still used by the 26.11.15 code, and every language here ships in the release.

| language | English | what is shown |
|---|---|---|
| he_IL | Append playlist item %1 | הוסף פריט רשימת השמעה% 1 |
| fr | Add marker: %1 | Ajout du marqueur: 1% |
| ga | Track: %1, Clip: %2 (transition) | Rian: «A», Gearrthóg:% 2 (aistriú) |
| zh_TW | Tone: %1Hz %2dB | 音調：%Hz %dB |

«A» stands for the value Shotcut fills in.

**Steps To Reproduce**
1. Settings → Language: Hebrew, restart Shotcut.
2. Open any media file and click "+" under the playlist to append it.
3. View → History: the entry reads "הוסף פריט רשימת השמעה% 1" (Append playlist item % 1).
4. With Language: French, append a clip to the timeline and add a marker: History reads "Ajout du marqueur: 1%" instead of the marker's name.

**Expected behavior**

The item number or marker name in place of `% 1` and `1%`, as in English.

**Screenshots**

History panel in Hebrew and in French (attached).

The translations come from Transifex, so they need fixing there.

<details><summary>All affected strings by language (line numbers in the translation files at 26.11.15)</summary>

**he_IL** (23, `shotcut_he_IL.ts`): 47, 52, 1296, 1389, 4485, 6944, 7572, 8993, 9003, 9008, 9018, 9028, 9033, 9038, 9349, 10936, 11716, 12384, 12426, 13788, 17126, 17141, 20347

**ga** (13, `shotcut_ga.ts`): 793, 7456, 9052, 9082, 9414, 9584, 9589, 9639, 10977, 13320, 13705, 20392, 22363

**hu_HU** (7, `shotcut_hu.ts`): 526, 589, 604, 614, 9734, 9760, 13373

**fr** (6, `shotcut_fr.ts`): 614, 6552, 9535, 9540, 9545, 12409

**ar** (4, `shotcut_ar.ts`): 9000, 9357, 13212, 13217

**de** (4, `shotcut_de.ts`): 3480, 9661, 9669, 9677

**gl** (4, `shotcut_gl.ts`): 4485, 10934, 12424, 20338

**fr_CA** (3, `shotcut_fr_CA.ts`): 328, 9548, 9553

**ro** (2, `shotcut_ro.ts`): 1511, 2751

**ru** (2, `shotcut_ru.ts`): 14111, 22363

**cs_CZ** (1, `shotcut_cs.ts`): 8742

**eu** (1, `shotcut_eu.ts`): 7289

**it_IT** (1, `shotcut_it.ts`): 2760

**th** (1, `shotcut_th.ts`): 3530

**zh-Hans** (1, `shotcut_zh-Hans.ts`): 1390

**zh_TW** (1, `shotcut_zh_TW.ts`): 12680

</details>

Found while bug hunting translation files with lexicon, a tool I built.
