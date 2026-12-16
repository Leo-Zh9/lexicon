# Tiled 1.12.2: live reproduction

Build: the official `Tiled-1.12.2_Linux_x86_64.AppImage` from the v1.12.2 GitHub release (sha256 matched the release digest), run on this Mac in an x86_64 Ubuntu 24.04 container on a virtual X display (`ops/live/`). Screenshots are the Tiled window, with its open menus where the step needs them; nothing else is on that display. Language is set as in Edit → Preferences → Interface → Language (stored as `Interface/Language` in tiled.conf), then a restart. The map is a generated 10×10 orthogonal map with one tile layer and an object layer holding two rectangles. Tiled's offer to turn on anonymous crash reports was declined.

## Thai (`th`): adding a second image layer hangs Tiled

1. Language: Thai, restart Tiled, open any map.
2. Layer → New → Image Layer. The new layer is named "เลเยอร์รูปภาพ", without the number English gives it ("Image Layer 1") (`02-th-first-image-layer.png`).
3. Layer → New → Image Layer again. Tiled stops responding: the menus stay open, Escape does nothing, and the process keeps a CPU busy (`03-th-second-image-layer-frozen.png`). Its stderr fills with `QString::arg: Argument missing: "เลเยอร์รูปภาพ", N`: 1.66 million lines right after the click and 3.97 million 15 seconds later, about 1 GB of log in the first run before I killed it.

Cause: `MapDocument::newLayerName` (mapdocument.cpp:1614-1622) loops on `tr("Image Layer %1").arg(++number)` until the name is unused. The Thai translation (`tiled_th.ts` line 4786) has no `%1`, so `arg()` returns the same name every time and the loop never ends once one image layer exists. Both the loop and the translation are unchanged on master (e165dd459). Thai is the only language whose translation of one of the four new-layer names lacks `%1`.

## Tamil (`ta`): undo text shows `%N`

1. Language: Tamil, restart Tiled, open the map.
2. Select the object layer, select both objects (Ctrl+A) and duplicate them (Ctrl+D).
3. Edit menu: the undo item reads "செயல்தவிர் %N பொருள்களை நகல்" with `%N` on screen where the count (2) should be (`01-ta-edit-undo-duplicate-objects.png`, enlarged in `-zoom.png`). Qt only replaces lowercase `%n`; the Tamil file writes `%N` in 25 plural messages.
