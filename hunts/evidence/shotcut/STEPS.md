# Shotcut 26.11.15: live reproduction

Build: the official `shotcut-linux-x86_64-26.11.15.AppImage` from the v26.11.15 GitHub release (sha256 matched the release digest), run on this Mac in an x86_64 Ubuntu 24.04 container on a virtual X display (`ops/live/`), with Mesa software rendering. `SHOTCUT_WATCHDOG=1` was set so Shotcut runs in one process; its watchdog child could not start under x86 emulation. Screenshots are the Shotcut window (and its open menu) captured with `xwd`, nothing else.

Language is set as in Settings → Language (stored as `language` in Shotcut.conf), then a restart. The clip is a generated 640×360 still image. All 16 affected languages ship in the AppImage, and the shipped `.qm` files carry the same text as the `.ts` files (checked with QTranslator for the two strings below).

## Hebrew (`he_IL`)

1. Settings → Language: Hebrew, restart Shotcut.
2. Open any media file, then click "+" under the playlist to append it.
3. View → History: the entry reads "הוסף פריט רשימת השמעה% 1" (Append playlist item % 1) instead of the item number (`01-he-history-append-playlist-item.png`, zoom in `-zoom.png`). Source: `QObject` "Append playlist item %1"; `shotcut_he_IL.ts` line 8993.

## French (`fr`)

1. Settings → Language: French, restart Shotcut.
2. Open any media file, click "+" in the timeline toolbar to append it, then click the marker button to add a marker.
3. View → History: the entry reads "Ajout du marqueur: 1%" instead of the marker's name (`02-fr-history-add-marker.png`, zoom in `-zoom.png`). Source: "Add marker: %1"; `shotcut_fr.ts` line 9535.

## Checked and not used

- Hungarian "Undo %1" (`Visszavonás 1%`) only appears in a progress dialog when undoing a timeline change takes over a second; the Edit menu's undo text uses another string and was correct in Hungarian.
- Turkish "%80/90 güvenli bölge" for "80/90% Safe Areas" is how Turkish writes a percentage. It was a false positive and the validator now treats percentage ranges as text.
