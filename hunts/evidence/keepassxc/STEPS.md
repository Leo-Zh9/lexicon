# KeePassXC 2.8.0: live reproduction

Build: the official `KeePassXC-2.8.0-1-aarch64.AppImage` from the 2.8.0 GitHub release (sha256 matched the release digest), run on this Mac inside an Ubuntu 24.04 container on a virtual X display (`ops/live/`). Each screenshot is one application window captured with `xwd -id`, not the screen. Database: a throwaway file made for this run, unlocked with a throwaway key file (no password), four entries, one with a TOTP secret.

Language is set the way a user sets it: Settings → General → Basic Settings → Language (stored as `GUI/Language` in keepassxc.ini), then a restart.

## Khmer (`km`)

1. Set Language to Khmer and restart KeePassXC.
2. Open a database with four entries.
3. The status bar at the bottom right reads "4 Entry(s)" in English (`01-km-unlocked-status-bar.png`). `keepassxc_km.ts` translates this message (`%1 ទិន្នន័យបញ្ចូល`, line 6149), but it has one plural form where Qt expects two for Khmer, so Qt uses the English source.
4. Delete three entries; the status bar reads "1 Entry(s)" (`02-km-status-bar-1-entry.png`).
5. Select the TOTP entry, then Entries → TOTP → Show TOTP (Ctrl+Shift+T). The dialog's title and Copy button are Khmer, but the countdown reads "Expires in 30 second(s)" in English (`03-km-totp-dialog.png`; `keepassxc_km.ts` line 10433 translates it).

Not reproduced as filed: selecting two entries and pressing Delete moves them to the recycle bin without any prompt, because "Security/NoConfirmMoveEntryToRecycleBin" defaults to true in 2.8.0 (Config.cpp:164). The "move %n entry(s) to the recycle bin?" prompt only appears after that setting is turned off. The permanent-delete prompt (deleting from the recycle bin) is in English too, but that message is untranslated in `keepassxc_km.ts`, so it is not this bug.

## Slovak (`sk`)

1. Set Language to Slovak and restart KeePassXC.
2. Open the database, select the TOTP entry, Entries → TOTP → Show TOTP (Ctrl+Shift+T).
3. The countdown reads "Uplynie v **% n** sekunda (s)": the placeholder is shown as text instead of the seconds left (`04-sk-totp-dialog.png`; `keepassxc_sk.ts` line 10431).
