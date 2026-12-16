### Describe the bug

With the interface in Thai, adding a second image layer freezes Tiled. `MapDocument::newLayerName` loops on `tr("Image Layer %1").arg(++number)` until the name is unused, but the Thai translation of "Image Layer %1" (`tiled_th.ts`, line 4786) has no `%1`. `arg()` then returns the same name every time and the loop never ends once one image layer exists. stderr fills with `QString::arg: Argument missing` (about 4 million lines in 15 seconds) and the window stops responding.

A guard in the loop (stop when the candidate doesn't change, or fall back to the untranslated pattern) would keep a translation from hanging the app. The Thai string itself needs `%1` on Weblate.

The same check found 43 translated strings in 8 languages with a placeholder Qt can't fill. Most are Tamil plural messages that write `%N`; Qt only replaces lowercase `%n`, so users see "%N" in undo texts such as "Duplicate %n Object(s)".

| language | English | what is shown |
|---|---|---|
| ta | Duplicate %n Object(s) | %N பொருள்களை நகல் |
| th | Image Layer %1 | เลเยอร์รูปภาพ |
| it | Move %n Object(s) to Layer | Sposta % oggetti al livello |
| fi | Unsupported map orientation: "%1" | Kartan suuntaa ei tueta: "% 1" |

### Steps to reproduce

1. Edit → Preferences → Interface → Language: Thai, restart Tiled, open any map.
2. Layer → New → Image Layer. The layer is named "เลเยอร์รูปภาพ" with no number.
3. Layer → New → Image Layer again. Tiled stops responding.
4. With Language: Tamil, select two objects and duplicate them (Ctrl+D). The Edit menu's undo item reads "செயல்தவிர் %N பொருள்களை நகல்".

Screenshots: the frozen window in Thai and the Edit menu in Tamil (attached).

### Expected behavior

A second image layer is added ("Image Layer 2" in English), and undo texts show the number of objects.

### OS version

Linux (Ubuntu 24.04); the loop and the translation files are the same on every platform

### Tiled version

1.12.2, official AppImage. The loop and the Thai string are unchanged on master at e165dd459.

<details><summary>All affected strings by language (line numbers in the translation files at 1.12.2)</summary>

**ta** (25, `tiled_ta.ts`): 3077, 3085, 3163, 3964, 3972, 4821, 4834, 4867, 4875, 4883, 4891, 4899, 5063, 5071, 5113, 5401, 5568, 5606, 5614, 5655, 7788, 7804, 7944, 7978, 8103

**th** (5, `tiled_th.ts`): 352, 658, 3327, 4786, 7286

**fi** (3, `tiled_fi.ts`): 1261, 4759, 6848

**nl** (3, `tiled_nl.ts`): 7780, 7788, 7986

**de** (2, `tiled_de.ts`): 7780, 7804

**it** (2, `tiled_it.ts`): 4226, 4883

**ru_RU** (2, `tiled_ru.ts`): 5421, 8137

**bg_BG** (1, `tiled_bg.ts`): 4226

</details>

Found while bug hunting translation files with lexicon, a tool I built.
