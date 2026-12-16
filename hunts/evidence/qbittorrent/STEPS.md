# qBittorrent 5.3.1: live reproduction

Build: the official `qbittorrent-5.3.1_x86_64.AppImage` from the release-5.3.1 GitHub release (sha256 matched the release digest). qBittorrent publishes no macOS build of 5.3.1 (the newest macOS build is 5.2.3), so the Linux release ran on this Mac in an x86_64 Ubuntu 24.04 container on a virtual X display (`ops/live/`). Screenshots are single windows captured with `xwd -id`, not the screen.

Language is set as in Tools → Options → Behavior → Language (stored as `Preferences\General\Locale` in qBittorrent.conf), followed by a restart. The legal notice was marked accepted in the same file. DHT, PeX and local peer discovery were off; the only peer was a seeder in the same container (aria2, upload capped at 150 KiB/s) found through a tracker on 127.0.0.1 (`ops/live/tracker.py`), so nothing touched a public network. The test torrents hold random bytes made for this run.

## Thai (`th`): ETA column

1. Language: Thai, restart.
2. Add a torrent that downloads with between 1 and 60 minutes left (here 286 MiB at about 148 KiB/s).
3. The ETA column (เวลาโดยประมาณ) reads "% 1 นาที" instead of the number of minutes (`01-th-eta-column.png`, enlarged in `01-th-eta-column-zoom.png`). Source: `misc.cpp` `tr("%1m")`; translation in `qbittorrent_th.ts` line 14134.

## Finnish (`fi`): "torrent added" notification

1. Language: Finnish, restart. Turn on Tools → Options → Advanced → "Display notifications for added torrents" (off by default; stored as `Application\GUI\Notifications\TorrentAdded`).
2. Add any torrent.
3. The desktop notification reads `"% 1" lisättiin.` instead of the torrent's name (`02-fi-torrent-added-notification.png`, shown by the dunst notification daemon). Source: `application.cpp:989` `tr("'%1' was added.")`; translation in `qbittorrent_fi.ts` line 1598.
