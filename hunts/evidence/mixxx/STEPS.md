# Mixxx 2.5.6: live reproduction

Build: `mixxx 2.5.6-1~noble` (arm64) from the Mixxx team's official Ubuntu PPA (ppa:mixxx/mixxx), run on this Mac in an Ubuntu 24.04 container on a virtual X display (`ops/live/`). There was no sound device, so Mixxx was continued without audio output. The library holds one generated 20-second test tone. Screenshots show only the Mixxx window and its open menus; nothing else is on that display.

Language is set as in Preferences → Interface → Locale (stored as `Locale` under `[Config]` in mixxx.cfg), followed by a restart, as Mixxx asks.

## Danish (`da`)

1. Locale: Danish, restart Mixxx.
2. Right-click one track in the library, open Load to → Deck.
3. All four entries read "Pladespiller 1" instead of Pladespiller 1, 2, 3 and 4 (`01-da-load-to-deck.png`, enlarged in `01-da-load-to-deck-zoom.png`). In the code each entry still loads its own deck (wtrackmenu.cpp connects entry i to deck i), so the four entries do different things under the same label; this was read in the code, not clicked live. Source: `wtrackmenu.cpp:963` `tr("Deck %1").arg(i)`; `mixxx_da.ts` line 15991 translates it as "Pladespiller 1".

## Persian (`fa`)

1. Locale: Persian, restart Mixxx.
2. Look at the library's column headers.
3. The Album and Artist headers read "کل %n آلبوم" and "کل %n هنرمند" (drawn right-to-left as "آلبوم n% کل"), with the `%n` marker on screen (`02-fa-library-headers.png`, enlarged in `02-fa-library-headers-zoom.png`). Source: `columncache.cpp` translates the header with no count; `mixxx_fa.ts` lines 315 and 325.
